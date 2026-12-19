
package core

// 영역 D 사거리·범위·흔적: 저격·거치·고지사격·범위사격·난사·기사·대각공격·장창·찔러공격·공성·투석·지형정비.
// 기대값은 testdata/v6/expected-D.json. 사수는 따로 말하지 않으면 궁병(사거리 2~3).

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6dShieldBase is a shot's base against a 방패술 target: B with the defense raised to floor(D × (1 + shield)).
func v6dShieldBase(B float64, D int, shield float64) float64 {
	return B - float64(v6Floor(float64(D), 1+shield)-D)
}

func TestV6D_SnipePrep(t *testing.T) {
	t.Run("D-snipe_prep-1", func(t *testing.T) {
		x := v6Expect(t, "D-snipe_prep-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"snipe_prep"}})
		h.setMP("a", 30)
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("reach5_before"), v6dCanAttack(h, "a", "E"))
		h.skill("a", "snipe", "a")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("a").MP)
		assert.Equal(t, x.Bool("reach5_after"), v6dCanAttack(h, "a", "E"))
		B := h.baseWithout("a", "E", "", nil)
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		h.nextOwnTurn()
		assert.Equal(t, x.Bool("reach5_next_turn"), v6dCanAttack(h, "a", "E"))
	})

	t.Run("D-snipe_prep-2", func(t *testing.T) {
		x := v6Expect(t, "D-snipe_prep-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"snipe_prep", "snipe_prep_2"}})
		h.setMP("a", 30)
		h.place("E5", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("E6", v6Unit{Side: "enemy", X: 2, Y: 0})
		h.sure()
		assert.Equal(t, x.Strs("prep_listed"), v6dSkillsAmong(h, "a", []string{"snipe"}))
		assert.Equal(t, x.Bool("reach5"), v6dCanAttack(h, "a", "E5"))
		assert.Equal(t, x.Bool("reach6"), v6dCanAttack(h, "a", "E6"))
		h.nextOwnTurn()
		assert.Equal(t, x.Bool("reach5_next_turn"), v6dCanAttack(h, "a", "E5"))
	})

	t.Run("D-snipe_prep-3", func(t *testing.T) {
		x := v6Expect(t, "D-snipe_prep-3")
		h := v6Arena(t)
		h.ground(2, 6, "u--")
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"snipe_prep", "snipe_prep_2", "highland_shot", "emplaced_reach"}})
		h.place("E9", v6Unit{Side: "enemy", X: 11, Y: 6, Traits: []string{"physical_ward"}})
		h.place("E10", v6Unit{Side: "enemy", X: 12, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("reach9"), v6dCanAttack(h, "a", "E9"))
		assert.Equal(t, x.Bool("reach10"), v6dCanAttack(h, "a", "E10"))
		B := h.baseWithout("a", "E9", "", func(f *v6H) { f.forget("E9", "physical_ward") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.attack("a", "E9"), "a", "E9")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
	})
}

func TestV6D_EmplacedReach(t *testing.T) {
	t.Run("D-emplaced_reach-1", func(t *testing.T) {
		x := v6Expect(t, "D-emplaced_reach-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"emplaced_reach"}})
		h.place("E5", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("E6", v6Unit{Side: "enemy", X: 2, Y: 0})
		h.sure()
		assert.Equal(t, x.Bool("reach5"), v6dCanAttack(h, "a", "E5"))
		assert.Equal(t, x.Bool("reach6"), v6dCanAttack(h, "a", "E6"))
		B := h.baseWithout("a", "E5", "", func(f *v6H) { f.forget("a", "emplaced_reach") })
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.attack("a", "E5"), "a", "E5").Damage)
	})

	t.Run("D-emplaced_reach-2", func(t *testing.T) {
		x := v6Expect(t, "D-emplaced_reach-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"emplaced_reach"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.place("E3", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.sure()
		assert.Equal(t, x.Bool("reach_before_move"), v6dCanAttack(h, "a", "E"), "거리 5, 제자리")
		h.move("a", 2, 7)
		assert.Equal(t, x.Bool("reach_after_move"), v6dCanAttack(h, "a", "E"), "거리 4, 걸은 뒤")
		assert.Equal(t, x.Bool("reach3_after_move"), v6dCanAttack(h, "a", "E3"))
	})

	t.Run("D-emplaced_reach-3", func(t *testing.T) {
		x := v6Expect(t, "D-emplaced_reach-3")
		for _, d := range []int{5, 7} {
			v := x.Sub("at" + string(rune('0'+d)))
			h := v6Arena(t)
			h.ground(2, 6, "u--")
			h.ground(2+d, 6, "u--")
			h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"emplaced_reach", "highland_shot"}})
			h.place("R", v6Unit{Side: "enemy", Class: "archer", X: 2 + d, Y: 6, Traits: []string{"highland_shot"}})
			h.sure()
			assert.Equal(t, v.Bool("reach"), v6dCanAttack(h, "a", "R"), "distance %d", d)
			Ba, Br := h.rawDamage("a", "R", ""), h.rawDamage("R", "a", "")
			r := h.attack("a", "R")
			assert.Equal(t, v6Floor(Ba, x.Float("k")), v6dOne(t, h, r, "a", "R").Damage)
			back := h.blows(r, "R", "a")
			require.Len(t, back, v.Int("counter_blows"), "distance %d", d)
			if len(back) > 0 {
				assert.Equal(t, v6Floor(Br, x.Float("counter_k")), back[0].Damage)
			}
		}
	})
}

func TestV6D_HighlandShot(t *testing.T) {
	t.Run("D-highland_shot-1", func(t *testing.T) {
		x := v6Expect(t, "D-highland_shot-1")
		h := v6Arena(t)
		h.ground(2, 6, "u--")
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"highland_shot"}})
		h.place("E5", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("E6", v6Unit{Side: "enemy", X: 2, Y: 0})
		h.sure()
		assert.Equal(t, x.Bool("reach5"), v6dCanAttack(h, "a", "E5"))
		assert.Equal(t, x.Bool("reach6"), v6dCanAttack(h, "a", "E6"))
		B := h.baseWithout("a", "E5", "", func(f *v6H) { f.forget("a", "highland_shot") })
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.attack("a", "E5"), "a", "E5").Damage, "구릉 피해 보너스 없음")
	})

	t.Run("D-highland_shot-2", func(t *testing.T) {
		x := v6Expect(t, "D-highland_shot-2")
		h := v6Arena(t)
		rows := map[string]int{"plain": 2, "mountain_path": 6, "waste_hill": 10}
		cells := map[string]string{"plain": "l--", "mountain_path": "r--", "waste_hill": "U--"}
		require.ElementsMatch(t, x.Sub("reach5").Keys(), keys(rows))
		for name, y := range rows {
			h.ground(2, y, cells[name])
			h.place("a_"+name, v6Unit{Class: "archer", X: 2, Y: y, Traits: []string{"highland_shot"}})
			h.place("E_"+name, v6Unit{Side: "enemy", X: 7, Y: y})
		}
		h.sure()
		for name := range rows {
			assert.Equal(t, x.Sub("reach5").Bool(name), v6dCanAttack(h, "a_"+name, "E_"+name), name)
		}
	})

	t.Run("D-highland_shot-3", func(t *testing.T) {
		x := v6Expect(t, "D-highland_shot-3")
		h := v6Arena(t)
		h.ground(2, 6, "u--")
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"highland_shot", "snipe_prep", "snipe_prep_2"}})
		h.place("S", v6Unit{Side: "enemy", X: 9, Y: 6, Traits: []string{"shield_art"}})
		h.place("T", v6Unit{Side: "enemy", X: 10, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("reach7"), v6dCanAttack(h, "a", "S"))
		assert.Equal(t, x.Bool("reach8"), v6dCanAttack(h, "a", "T"))
		B := h.baseWithout("a", "S", "", func(f *v6H) { f.forget("S", "shield_art") })
		D := h.stats("S").Defense
		b := v6dOne(t, h, h.attack("a", "S"), "a", "S")
		assert.Equal(t, v6Floor(v6dShieldBase(B, D, x.Float("shield")), 1), b.Damage, "B %.1f D %d", B, D)
	})
}

// v6dCrossField places the cross the range-shot cases shoot at: E0 at (5,6) three cells from the archer at
// (2,6), the four cells around it and the four corners, each only when named in at.
func v6dCrossField(h *v6H, at map[string][2]int, traits map[string][]string) {
	for id, p := range at {
		u := v6Unit{Side: "enemy", X: p[0], Y: p[1], Traits: traits[id]}
		h.place(id, u)
	}
}

func TestV6D_RangeShot(t *testing.T) {
	cross := map[string][2]int{"E0": {5, 6}, "E1": {5, 5}, "E2": {6, 6}, "E3": {5, 7}, "E4": {4, 6}}
	corners := map[string][2]int{"C1": {4, 5}, "C2": {6, 5}, "C3": {4, 7}, "C4": {6, 7}}
	all := map[string][2]int{}
	for k, v := range cross {
		all[k] = v
	}
	for k, v := range corners {
		all[k] = v
	}

	t.Run("D-range_shot-1", func(t *testing.T) {
		x := v6Expect(t, "D-range_shot-1")
		g := v6Arena(t)
		g.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"range_shot"}})
		v6dCrossField(g, all, nil)
		g.sure()
		r := g.attack("a", "E0")
		assert.Len(t, g.blows(r, "a", ""), x.Int("unprepared_blows"), "준비하지 않으면 단일 사격")

		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"range_shot"}})
		h.setMP("a", 30)
		v6dCrossField(h, all, nil)
		h.sure()
		B := map[string]float64{}
		for id := range all {
			B[id] = h.rawDamage("a", id, "")
		}
		h.skill("a", "cross_shot", "a")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("a").MP)
		assert.Equal(t, x.Int("at100_side"), v6Floor(100, x.Float("side_share")))
		r = h.attack("a", "E0")
		assert.Equal(t, v6Floor(B["E0"], x.Float("center_k")), v6dOne(t, h, r, "a", "E0").Damage)
		for _, id := range x.Strs("sides") {
			assert.Equal(t, v6Floor(B[id], x.Float("side_share")), v6dOne(t, h, r, "a", id).Damage, id)
		}
		for _, id := range x.Strs("spared") {
			assert.Empty(t, h.blows(r, "a", id), id)
		}
	})

	t.Run("D-range_shot-2", func(t *testing.T) {
		x := v6Expect(t, "D-range_shot-2")
		g := v6Arena(t)
		g.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"range_shot", "range_shot_2"}})
		g.setMP("a", 30)
		v6dCrossField(g, all, nil)
		g.sure()
		assert.ElementsMatch(t, x.Strs("prep_skills"), v6dSkillsAmong(g, "a", []string{"cross_shot", "square_shot"}))
		r := g.attack("a", "E0")
		assert.Len(t, g.blows(r, "a", ""), x.Int("unprepared_blows"), "상시 범위는 없다")

		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"range_shot", "range_shot_2"}})
		h.setMP("a", 30)
		v6dCrossField(h, all, nil)
		h.sure()
		B := map[string]float64{}
		for id := range all {
			B[id] = h.rawDamage("a", id, "")
		}
		h.skill("a", "square_shot", "a")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("a").MP)
		r = h.attack("a", "E0")
		assert.Equal(t, v6Floor(B["E0"], x.Float("center_k")), v6dOne(t, h, r, "a", "E0").Damage)
		for _, id := range x.Strs("sides") {
			assert.Equal(t, v6Floor(B[id], x.Float("side_share")), v6dOne(t, h, r, "a", id).Damage, id)
		}
		for _, id := range x.Strs("corners") {
			assert.Equal(t, v6Floor(B[id], x.Float("corner_share")), v6dOne(t, h, r, "a", id).Damage, id)
		}
	})

	t.Run("D-range_shot-3", func(t *testing.T) {
		x := v6Expect(t, "D-range_shot-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"range_shot"}})
		h.setMP("a", 30)
		h.place("E0", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("W", v6Unit{Side: "enemy", X: 5, Y: 5, Traits: []string{"physical_ward"}})
		h.place("R", v6Unit{Side: "enemy", Class: "archer", X: 4, Y: 6})
		h.sure()
		BW := h.baseWithout("a", "W", "", func(f *v6H) { f.forget("W", "physical_ward") })
		BR, Back := h.rawDamage("a", "R", ""), h.rawDamage("R", "a", "")
		h.skill("a", "cross_shot", "a")
		r := h.attack("a", "E0")
		assert.Equal(t, v6Floor(BW, x.Float("ward_k")*x.Float("side_share")), v6dOne(t, h, r, "a", "W").Damage, "BW %.1f", BW)
		assert.Equal(t, v6Floor(BR, x.Float("side_share")), v6dOne(t, h, r, "a", "R").Damage)
		back := h.blows(r, "R", "a")
		require.Len(t, back, x.Int("counter_blows"), "맞은 궁병의 반격")
		assert.Equal(t, v6Floor(Back, x.Float("counter_k")), back[0].Damage)
	})
}

func TestV6D_Volley(t *testing.T) {
	place := func(h *v6H, ids map[string][2]int) {
		for id, p := range ids {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1]})
		}
	}

	t.Run("D-volley-1", func(t *testing.T) {
		x := v6Expect(t, "D-volley-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"volley"}})
		h.setMP("a", 60)
		place(h, map[string][2]int{"E1": {2, 5}, "E2": {4, 6}, "E3": {2, 9}, "E4": {6, 6}})
		h.sure()
		B := map[string]float64{}
		for _, id := range x.Strs("hit") {
			B[id] = h.rawDamage("a", id, "barrage")
		}
		r := h.skill("a", "barrage", "E2")
		for _, id := range x.Strs("hit") {
			assert.Equal(t, v6Floor(B[id], x.Float("k")), v6dOne(t, h, r, "a", id).Damage, id)
		}
		for _, id := range x.Strs("spared") {
			assert.Empty(t, h.blows(r, "a", id), id)
		}
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("a").MP)
	})

	t.Run("D-volley-2", func(t *testing.T) {
		x := v6Expect(t, "D-volley-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"volley"}})
		h.place("l", v6Unit{X: 2, Y: 9, Traits: []string{"volley"}})
		place(h, map[string][2]int{"E": {4, 6}, "F": {3, 9}})
		h.sure()
		h.setMP("a", x.Int("mp_short"))
		assert.Equal(t, x.Bool("short_casts"), v6dCanCast(h, "a", "barrage", "E"))
		h.setMP("a", x.Int("mp_short")+1)
		assert.Equal(t, x.Bool("archer_casts"), v6dCanCast(h, "a", "barrage", "E"))
		h.setMP("l", 60)
		assert.Equal(t, x.Bool("melee_casts"), v6dCanCast(h, "l", "barrage", "F"))
	})

	t.Run("D-volley-3", func(t *testing.T) {
		x := v6Expect(t, "D-volley-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"volley", "snipe_prep", "snipe_prep_2"}})
		h.setMP("a", 60)
		place(h, map[string][2]int{"E2": {4, 6}, "E5": {7, 6}, "G": {2, 9}, "E6": {8, 6}})
		h.status("G", "ward_physical", 3, 0)
		h.sure()
		B := map[string]float64{}
		for _, id := range x.Strs("hit") {
			B[id] = h.rawDamage("a", id, "barrage")
		}
		r := h.skill("a", "barrage", "E2")
		for _, id := range x.Strs("hit") {
			assert.Equal(t, v6Floor(B[id], x.Float("k")), v6dOne(t, h, r, "a", id).Damage, id)
		}
		g := h.blows(r, "a", "G")
		require.Len(t, g, 1)
		assert.True(t, g[0].Miss)
		assert.Equal(t, x.Str("blocked_text"), g[0].Text)
		assert.Equal(t, x.Ints("ward_after"), v6dStatus(h, "G", "ward_physical"))
		assert.Empty(t, h.blows(r, "a", "E6"))
	})
}

func TestV6D_HorseArchery(t *testing.T) {
	t.Run("D-horse_archery-1", func(t *testing.T) {
		x := v6Expect(t, "D-horse_archery-1")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "light_cavalry", X: 3, Y: 6, Traits: []string{"horse_archery"}})
		h.place("E", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("F", v6Unit{Side: "enemy", X: 3, Y: 9})
		h.sure()
		assert.Equal(t, x.Bool("reach2"), v6dCanAttack(h, "c", "E"))
		assert.Equal(t, x.Bool("reach3"), v6dCanAttack(h, "c", "F"))
		B := h.baseWithout("c", "E", "", nil)
		r := h.attack("c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "c", "E").Damage)
		assert.Len(t, h.blows(r, "E", "c"), x.Int("counter_blows"))
	})

	t.Run("D-horse_archery-2", func(t *testing.T) {
		x := v6Expect(t, "D-horse_archery-2")
		h := v6Arena(t)
		h.place("i", v6Unit{X: 3, Y: 2, Traits: []string{"horse_archery"}})
		h.place("c", v6Unit{Class: "light_cavalry", X: 3, Y: 6})
		h.place("Ei", v6Unit{Side: "enemy", X: 5, Y: 2})
		h.place("Ec", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("foot_reach2"), v6dCanAttack(h, "i", "Ei"))
		assert.Equal(t, x.Bool("untrained_rider_reach2"), v6dCanAttack(h, "c", "Ec"))
	})

	t.Run("D-horse_archery-3", func(t *testing.T) {
		x := v6Expect(t, "D-horse_archery-3")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "light_cavalry", X: 3, Y: 6, Traits: []string{"horse_archery", "snipe_prep", "snipe_prep_2"}})
		h.place("E4", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("E5", v6Unit{Side: "enemy", X: 3, Y: 11})
		h.sure()
		assert.Equal(t, x.Bool("reach4"), v6dCanAttack(h, "c", "E4"))
		assert.Equal(t, x.Bool("reach5"), v6dCanAttack(h, "c", "E5"))

		for _, d := range []int{2, 1} {
			g := v6Arena(t)
			g.place("c", v6Unit{Class: "light_cavalry", X: 3, Y: 6, Traits: []string{"horse_archery", "snipe_prep", "snipe_prep_2"}})
			g.place("S", v6Unit{Side: "enemy", X: 3 + d, Y: 6, Traits: []string{"shield_art"}})
			g.sure()
			B := g.baseWithout("c", "S", "", func(f *v6H) { f.forget("S", "shield_art") })
			D := g.stats("S").Defense
			r := g.attack("c", "S")
			shield := 0.0
			if d == 2 {
				shield = x.Float("shield")
			}
			assert.Equal(t, v6Floor(v6dShieldBase(B, D, shield), 1), v6dOne(t, g, r, "c", "S").Damage, "distance %d", d)
			assert.Len(t, g.blows(r, "S", "c"), x.Sub("counter_blows").Int(map[int]string{1: "melee", 2: "shot"}[d]), "distance %d", d)
		}
	})
}

func TestV6D_Diagonal(t *testing.T) {
	t.Run("D-diagonal-1", func(t *testing.T) {
		x := v6Expect(t, "D-diagonal-1")
		h := v6Arena(t)
		h.place("d", v6Unit{X: 5, Y: 6, Traits: []string{"diagonal"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.sure()
		assert.Equal(t, x.Bool("reach_diagonal"), v6dCanAttack(h, "d", "E"))
		B := h.baseWithout("d", "E", "", nil)
		r := h.attack("d", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "d", "E").Damage)
		assert.Len(t, h.blows(r, "E", "d"), x.Int("counter_blows"))
	})

	t.Run("D-diagonal-2", func(t *testing.T) {
		x := v6Expect(t, "D-diagonal-2")
		h := v6Arena(t)
		h.place("n", v6Unit{X: 5, Y: 2})
		h.place("En", v6Unit{Side: "enemy", X: 6, Y: 3})
		h.place("d", v6Unit{X: 5, Y: 7, Traits: []string{"diagonal"}})
		h.place("E2", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.sure()
		assert.Equal(t, x.Bool("untrained_diagonal"), v6dCanAttack(h, "n", "En"))
		assert.Equal(t, x.Bool("straight_2"), v6dCanAttack(h, "d", "E2"))
	})

	t.Run("D-diagonal-3", func(t *testing.T) {
		x := v6Expect(t, "D-diagonal-3")
		h := v6Arena(t)
		h.place("d", v6Unit{X: 5, Y: 6, Traits: []string{"diagonal", "long_spear"}})
		h.place("E1", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 6, Y: 7, Traits: []string{"diagonal"}})
		h.place("E3", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.place("E4", v6Unit{Side: "enemy", X: 4, Y: 4})
		h.sure()
		for id, k := range map[string]string{"E1": "straight_2", "E2": "diagonal_1", "E3": "knight_3", "E4": "diagonal_2_1"} {
			assert.Equal(t, x.Sub("reach").Bool(k), v6dCanAttack(h, "d", id), id)
		}
		Bback := h.rawDamage("E2", "d", "")
		r := h.attack("d", "E2")
		back := h.blows(r, "E2", "d")
		require.Len(t, back, 1, "E2 strikes back diagonally")
		assert.Equal(t, v6Floor(Bback, x.Float("counter_k")), back[0].Damage)
	})
}

func TestV6D_LongSpear(t *testing.T) {
	t.Run("D-long_spear-1", func(t *testing.T) {
		x := v6Expect(t, "D-long_spear-1")
		h := v6Arena(t)
		h.place("p", v6Unit{X: 5, Y: 6, Traits: []string{"long_spear"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("reach_straight_2"), v6dCanAttack(h, "p", "E"))
		B := h.baseWithout("p", "E", "", nil)
		r := h.attack("p", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "p", "E").Damage)
		assert.Len(t, h.blows(r, "E", "p"), x.Int("counter_blows"))
	})

	t.Run("D-long_spear-2", func(t *testing.T) {
		x := v6Expect(t, "D-long_spear-2")
		h := v6Arena(t)
		h.place("p", v6Unit{X: 5, Y: 6, Traits: []string{"long_spear"}})
		h.place("E3", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.place("Ed", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.place("E2", v6Unit{Side: "enemy", X: 5, Y: 8})
		h.sure()
		assert.Equal(t, x.Bool("straight_3"), v6dCanAttack(h, "p", "E3"))
		assert.Equal(t, x.Bool("diagonal_1"), v6dCanAttack(h, "p", "Ed"))
		assert.Equal(t, x.Bool("straight_2"), v6dCanAttack(h, "p", "E2"))
	})

	t.Run("D-long_spear-3", func(t *testing.T) {
		x := v6Expect(t, "D-long_spear-3")
		h := v6Arena(t)
		h.place("p", v6Unit{X: 5, Y: 6, Traits: []string{"long_spear"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"long_spear", "physical_ward"}})
		h.sure()
		B := h.baseWithout("p", "E", "", func(f *v6H) { f.forget("E", "physical_ward") })
		Bback := h.rawDamage("E", "p", "")
		r := h.attack("p", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "p", "E").Damage)
		back := h.blows(r, "E", "p")
		require.Len(t, back, x.Int("counter_blows"))
		assert.Equal(t, v6Floor(Bback, x.Float("counter_k")), back[0].Damage)
	})
}

func TestV6D_Pierce(t *testing.T) {
	t.Run("D-pierce-1", func(t *testing.T) {
		x := v6Expect(t, "D-pierce-1")
		h := v6Arena(t)
		h.place("p", v6Unit{X: 5, Y: 6, Traits: []string{"pierce"}})
		h.setMP("p", 30)
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 7, Y: 6, Stats: [6]int{49, 50, 50, 50, 50, 50}}) // 통솔 49: B가 20의 배수가 아니게(P-170)
		h.place("E3", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.sure()
		B1, B2 := h.rawDamage("p", "E1", ""), h.rawDamage("p", "E2", "")
		h.skill("p", "penetrate", "p")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("p").MP)
		r := h.attack("p", "E1")
		assert.Equal(t, v6Floor(B1, x.Float("aim_k")), v6dOne(t, h, r, "p", "E1").Damage)
		assert.Equal(t, v6Floor(B2, x.Float("behind_share")), v6dOne(t, h, r, "p", "E2").Damage)
		assert.Empty(t, h.blows(r, "p", "E3"))
		assert.Equal(t, x.Ints("prep_after"), v6dStatus(h, "p", "prep_pierce"), "준비는 공격 뒤 사라진다")
	})

	t.Run("D-pierce-2", func(t *testing.T) {
		x := v6Expect(t, "D-pierce-2")
		for _, eq := range []string{"serpent_spear", "serpent_spear_2"} {
			v := x.Sub(eq)
			h := v6Arena(t)
			h.place("p", v6Unit{Class: "pikeman", X: 5, Y: 6, Traits: []string{"pierce"}, Equip: []string{eq}})
			h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.place("E2", v6Unit{Side: "enemy", X: 7, Y: 6})
			h.sure()
			assert.Equal(t, v.Strs("prep_listed"), v6dSkillsAmong(h, "p", []string{"penetrate"}), eq)
			B2 := h.rawDamage("p", "E2", "")
			r := h.attack("p", "E1")
			assert.Equal(t, v6Floor(B2, v.Float("behind_share")), v6dOne(t, h, r, "p", "E2").Damage, eq)
		}
	})

	t.Run("D-pierce-3", func(t *testing.T) {
		x := v6Expect(t, "D-pierce-3")
		h := v6Arena(t)
		h.place("p", v6Unit{Class: "pikeman", X: 5, Y: 6, Traits: []string{"side_strike"}, Equip: []string{"serpent_spear"}})
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("W", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"physical_ward"}})
		h.place("F", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.sure()
		BW := h.baseWithout("p", "W", "", func(f *v6H) { f.forget("W", "physical_ward") })
		BF := h.rawDamage("p", "F", "")
		r := h.attack("p", "E1")
		assert.Equal(t, v6Floor(BW, x.Float("ward_k")*x.Float("behind_share")), v6dOne(t, h, r, "p", "W").Damage, "BW %.1f", BW)
		assert.Equal(t, v6Floor(BF, x.Float("flank_share")), v6dOne(t, h, r, "p", "F").Damage)
	})
}

func TestV6D_Siegecraft(t *testing.T) {
	t.Run("D-siegecraft-1", func(t *testing.T) {
		x := v6Expect(t, "D-siegecraft-1")
		h := v6Arena(t)
		h.ground(5, 6, "lo-")
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"siegecraft"}})
		h.place("E", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		Bplain := h.baseWithout("a", "E", "", func(f *v6H) { f.moveTo("E", 5, 9) })
		D := float64(h.stats("E").Defense)
		nosiege := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("a", "siegecraft") })
		assert.InDelta(t, Bplain-(x.Float("castle_factor")-1)*D, nosiege, 1e-6, "대조: 성 칸 배율")
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		assert.Equal(t, v6Floor(Bplain-(x.Float("capped_factor")-1)*D, 1), b.Damage)
	})

	t.Run("D-siegecraft-2", func(t *testing.T) {
		x := v6Expect(t, "D-siegecraft-2")
		h := v6Arena(t)
		h.ground(5, 6, "d--")
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"siegecraft"}})
		h.place("T", v6Unit{Side: "enemy", Class: "light_cavalry", X: 5, Y: 6})
		h.sure()
		Bplain := h.baseWithout("a", "T", "", func(f *v6H) { f.moveTo("T", 5, 9) })
		D := float64(h.stats("T").Defense)
		b := v6dOne(t, h, h.attack("a", "T"), "a", "T")
		assert.Equal(t, v6Floor(Bplain-(x.Float("factor")-1)*D, 1), b.Damage, "상한은 낮은 배율을 올리지 않는다")
	})

	t.Run("D-siegecraft-3", func(t *testing.T) {
		x := v6Expect(t, "D-siegecraft-3")
		h := v6Arena(t)
		h.ground(6, 6, "lo-")
		h.ground(6, 9, "d--")
		h.place("c1", v6Unit{Class: "light_cavalry", X: 5, Y: 6, Equip: []string{"azure_halberd"}})
		h.place("c2", v6Unit{Class: "light_cavalry", X: 5, Y: 9, Equip: []string{"azure_halberd"}})
		h.place("T1", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"terrain_footing"}})
		h.place("T2", v6Unit{Side: "enemy", Class: "light_cavalry", X: 6, Y: 9, Equip: []string{"dilu"}})
		h.sure()
		require.Contains(t, h.traitsOf("c1"), "siegecraft", "청룡극이 공성을 준다")
		B1 := h.baseWithout("c1", "T1", "", func(f *v6H) {
			f.forget("T1", "terrain_footing")
			f.moveTo("T1", 12, 2)
		})
		B2 := h.baseWithout("c2", "T2", "", func(f *v6H) { f.moveTo("T2", 12, 4) })
		D1, D2 := float64(h.stats("T1").Defense), float64(h.stats("T2").Defense)
		b1 := v6dOne(t, h, h.attack("c1", "T1"), "c1", "T1")
		assert.Equal(t, v6Floor(B1-(x.Float("t1_factor")-1)*D1, 1), b1.Damage, "1.2 + 0.1 → 상한 1.0")
		b2 := v6dOne(t, h, h.attack("c2", "T2"), "c2", "T2")
		assert.Equal(t, v6Floor(B2-(x.Float("t2_factor")-1)*D2, 1), b2.Damage, "0.9 → 하한 1.0 → 상한 1.0")
	})
}

func TestV6D_StoneMark(t *testing.T) {
	t.Run("D-stone_mark-1", func(t *testing.T) {
		x := v6Expect(t, "D-stone_mark-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"stone_mark"}})
		h.place("E", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		B := h.baseWithout("a", "E", "", nil)
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.attack("a", "E"), "a", "E").Damage)
		cells := x.Strs("cell_by_round")
		assert.Equal(t, cells[0], h.cell(5, 6), "round 1")
		for round := 2; round <= len(cells); round++ {
			h.nextOwnTurn()
			assert.Equal(t, cells[round-1], h.cell(5, 6), "round %d", round)
		}
	})

	t.Run("D-stone_mark-2", func(t *testing.T) {
		x := v6Expect(t, "D-stone_mark-2")
		m := v6Arena(t)
		m.place("l", v6Unit{X: 5, Y: 6, Traits: []string{"stone_mark"}})
		m.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		m.sure()
		m.attack("l", "E")
		assert.Equal(t, x.Str("melee_cell"), m.cell(6, 6))

		s := v6Arena(t)
		s.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"stone_mark"}})
		s.place("E", v6Unit{Side: "enemy", X: 5, Y: 6})
		s.sure()
		s.pin(rollHit, 99)
		bs := s.blows(s.attack("a", "E"), "a", "E")
		require.Len(t, bs, 1)
		require.True(t, bs[0].Miss, "hit chance below 100")
		assert.Equal(t, x.Str("miss_cell"), s.cell(5, 6))

		d := v6Arena(t)
		d.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"stone_mark"}})
		d.place("E", v6Unit{Side: "enemy", X: 5, Y: 6})
		d.sure()
		d.pin(rollDouble, 0)
		B := d.baseWithout("a", "E", "", nil)
		bs = d.blows(d.attack("a", "E"), "a", "E")
		ks := x.Floats("double_k")
		require.Len(t, bs, len(ks))
		for i, k := range ks {
			assert.Equal(t, v6Floor(B, k), bs[i].Damage, "strike %d", i+1)
		}
		assert.Equal(t, x.Str("double_cell"), d.cell(5, 6))
	})

	t.Run("D-stone_mark-3", func(t *testing.T) {
		x := v6Expect(t, "D-stone_mark-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"stone_mark", "range_shot"}})
		h.setMP("a", 30)
		for id, p := range map[string][2]int{"E0": {5, 6}, "E1": {5, 5}, "G": {6, 6}, "E4": {4, 6}} {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1]})
		}
		h.status("G", "ward_physical", 3, 0)
		h.sure()
		h.skill("a", "cross_shot", "a")
		h.attack("a", "E0")
		cells := x.Sub("cells")
		for _, name := range cells.Keys() {
			p := map[string][2]int{"center": {5, 6}, "north_hit": {5, 5}, "east_warded": {6, 6}, "south_empty": {5, 7}, "west_hit": {4, 6}}[name]
			assert.Equal(t, cells.Str(name), h.cell(p[0], p[1]), name)
		}
	})
}

func TestV6D_TerrainMend(t *testing.T) {
	t.Run("D-terrain_mend-1", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_mend-1")
		h := v6Arena(t)
		h.place("M", v6Unit{X: 3, Y: 6, Traits: []string{"terrain_mend"}})
		h.setMP("M", 20)
		h.place("A", v6Unit{X: 6, Y: 6})
		h.mark(6, 6, "fire", 3)
		h.mark(7, 6, "water", 3)
		h.mark(5, 5, "earth", 3)
		h.mark(8, 6, "earth", 3)
		h.skill("M", "terrain_mend", "A")
		for _, p := range [][2]int{{6, 6}, {7, 6}, {5, 5}} {
			assert.Equal(t, x.Str("inside_cell"), h.cell(p[0], p[1]), "%v", p)
		}
		assert.Equal(t, x.Str("outside_cell"), h.cell(8, 6))
		assert.Equal(t, 20-x.Int("mp_cost"), h.unit("M").MP)
	})

	t.Run("D-terrain_mend-2", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_mend-2")
		h := v6Arena(t)
		h.place("M", v6Unit{X: 3, Y: 6, Traits: []string{"terrain_mend"}})
		h.setMP("M", 40)
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 8})
		h.place("F", v6Unit{X: 7, Y: 6})
		h.place("A", v6Unit{X: 5, Y: 6})
		h.ground(6, 7, "l-e")
		h.mark(4, 7, "earth", 3)
		assert.Equal(t, x.Bool("on_enemy"), v6dCanCast(h, "M", "terrain_mend", "E"))
		assert.Equal(t, x.Bool("ally_at_4"), v6dCanCast(h, "M", "terrain_mend", "F"))
		h.skill("M", "terrain_mend", "A")
		assert.Equal(t, x.Str("stage_ember_cell"), h.cell(6, 7), "전장이 처음부터 가진 상태는 남는다")
		assert.Equal(t, x.Str("mark_cell"), h.cell(4, 7))
	})

	t.Run("D-terrain_mend-3", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_mend-3")
		h := v6Arena(t)
		h.place("M", v6Unit{X: 3, Y: 6, Traits: []string{"terrain_mend"}})
		h.place("A", v6Unit{X: 5, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 8, Y: 6, Traits: []string{"earth", "earthcraft"}})
		h.sure()
		h.endSide()
		h.setMP("E", 60)
		b := v6dOne(t, h, h.skill("E", "rockfall", "A"), "E", "A")
		require.True(t, b.Crit, "지공: 지계 책략은 확정 치명")
		assert.Equal(t, x.Str("after_enemy_cell"), h.cell(5, 6))
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		h.setMP("M", 20)
		h.skill("M", "terrain_mend", "A")
		assert.Equal(t, x.Str("after_mend_cell"), h.cell(5, 6))
	})
}
