
package core

// 영역 D 이동·이동 방해: 이동력상승·돌격·행군, 이동속도 저하·견제사격·저지·유인.
// 이동 범위는 평지 한 줄을 따라 이동 명령이 받아들여지는 가장 먼 칸(v6dFarthest)으로 잰다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6dShotInEnemyTurn ends the player's side, lets the enemy archer shoot the target and ends the enemy side:
// the player's next turn starts with whatever the shot left.
func v6dShotInEnemyTurn(t *testing.T, h *v6H, archer, target string) {
	t.Helper()
	h.endSide()
	require.Equal(t, "enemy", h.e.state.Turn)
	h.attack(archer, target)
	h.endSide()
	require.Equal(t, "ally", h.e.state.Turn)
}

func TestV6D_Dash(t *testing.T) {
	t.Run("D-dash-1", func(t *testing.T) {
		x := v6Expect(t, "D-dash-1")
		h := v6Arena(t)
		h.place("d", v6Unit{X: 1, Y: 6, Traits: []string{"dash"}})
		h.place("n", v6Unit{X: 1, Y: 9})
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "d", 1, 0))
		assert.Equal(t, x.Int("control_farthest"), v6dFarthest(h, "n", 1, 0))
	})

	t.Run("D-dash-2", func(t *testing.T) {
		x := v6Expect(t, "D-dash-2")
		h := v6Arena(t)
		h.place("j", v6Unit{X: 1, Y: 2, Equip: []string{"jueying"}})
		h.place("jd", v6Unit{X: 1, Y: 8, Traits: []string{"dash"}, Equip: []string{"jueying"}})
		assert.Contains(t, h.traitsOf("jd"), "dash_2")
		assert.NotContains(t, h.traitsOf("jd"), "dash", "같은 무리는 최고 단계 하나")
		assert.Equal(t, x.Int("equip_farthest"), v6dFarthest(h, "j", 1, 0))
		assert.Equal(t, x.Int("learned_and_equip_farthest"), v6dFarthest(h, "jd", 1, 0))
	})

	t.Run("D-dash-3", func(t *testing.T) {
		x := v6Expect(t, "D-dash-3")
		h := v6Arena(t)
		h.place("d", v6Unit{X: 1, Y: 6, Traits: []string{"dash"}})
		h.place("R", v6Unit{Side: "enemy", Class: "archer", X: 1, Y: 9, Traits: []string{"spell_slowness"}})
		h.sure()
		v6dShotInEnemyTurn(t, h, "R", "d")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "d", "speed"))
		assert.Equal(t, x.Int("slowed_farthest"), v6dFarthest(h, "d", 1, 0))
		h.nextOwnTurn()
		assert.Equal(t, x.Int("recovered_farthest"), v6dFarthest(h, "d", 1, 0))
	})
}

func TestV6D_Charge(t *testing.T) {
	// The foe at (4,5) holds (4,6) in its zone of control; the walker starts at (2,6) and walks east.
	field := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("c", v6Unit{X: 2, Y: 6, Traits: traits})
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 5})
		return h
	}

	t.Run("D-charge-1", func(t *testing.T) {
		x := v6Expect(t, "D-charge-1")
		h := field(t, "charge")
		assert.Equal(t, x.Bool("past_zoc"), v6dCanMove(h, "c", 6, 6))
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "c", 1, 0))
		n := field(t)
		assert.Equal(t, x.Bool("control_past_zoc"), v6dCanMove(n, "c", 6, 6))
		assert.Equal(t, x.Int("control_farthest"), v6dFarthest(n, "c", 1, 0))
	})

	t.Run("D-charge-2", func(t *testing.T) {
		x := v6Expect(t, "D-charge-2")
		h := field(t, "charge", "charge_2")
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "c", 1, 0))
		g := v6Arena(t)
		g.place("c", v6Unit{X: 2, Y: 6, Traits: []string{"charge"}})
		g.place("E", v6Unit{Side: "enemy", X: 4, Y: 5})
		g.place("B", v6Unit{Side: "enemy", X: 5, Y: 6})
		assert.Equal(t, x.Int("blocked_farthest"), v6dFarthest(g, "c", 1, 0), "적이 선 칸은 지나가지 못한다")
	})

	t.Run("D-charge-3", func(t *testing.T) {
		x := v6Expect(t, "D-charge-3")
		h := field(t, "charge", "charge_2")
		h.place("R", v6Unit{Side: "enemy", Class: "archer", X: 2, Y: 9, Traits: []string{"spell_slowness"}})
		h.sure()
		v6dShotInEnemyTurn(t, h, "R", "c")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "c", "speed"))
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "c", 1, 0))
	})
}

func TestV6D_March(t *testing.T) {
	leader := [6]int{100, 50, 50, 50, 50, 50} // 통솔 100: 최대 병법치 94

	t.Run("D-march-1", func(t *testing.T) {
		x := v6Expect(t, "D-march-1")
		h := v6Arena(t)
		h.place("m", v6Unit{X: 1, Y: 6, Stats: leader, Traits: []string{"march"}})
		require.Equal(t, x.Int("max_mp"), h.stats("m").MaxMP)
		h.setMP("m", x.Int("mp"))
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "m", 1, 0))
		h.setMP("m", 0)
		assert.Equal(t, x.Int("farthest_at_0"), v6dFarthest(h, "m", 1, 0))
	})

	t.Run("D-march-2", func(t *testing.T) {
		x := v6Expect(t, "D-march-2")
		h := v6Arena(t)
		h.place("m", v6Unit{X: 1, Y: 6, Stats: leader, Traits: []string{"march"}})
		require.Equal(t, x.Int("max_mp"), h.stats("m").MaxMP)
		mps, want := x.Ints("mp"), x.Ints("farthest")
		require.Len(t, want, len(mps))
		for i, mp := range mps {
			h.setMP("m", mp)
			assert.Equal(t, want[i], v6dFarthest(h, "m", 1, 0), "병법치 %d", mp)
		}
	})

	t.Run("D-march-3", func(t *testing.T) {
		x := v6Expect(t, "D-march-3")
		h := v6Arena(t)
		h.place("m", v6Unit{X: 1, Y: 6, Stats: leader, Traits: []string{"march", "charge_aim"}})
		h.place("P", v6Unit{X: 1, Y: 5, Traits: []string{"forced_march"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 9})
		h.sure()
		h.clearStatus("m")
		h.nextOwnTurn()
		h.setMP("m", x.Int("mp"))
		assert.Equal(t, x.Ints("aura_speed"), v6dStatus(h, "m", "speed"))
		assert.Equal(t, x.Int("farthest"), v6dFarthest(h, "m", 1, 0))
		h.moveTo("E", 7, 6)
		still := h.fork()
		still.moveTo("m", 6, 6)
		base := still.hitChance("m", "E", "")
		h.move("m", 6, 6)
		assert.Equal(t, x.Int("mp"), h.unit("m").MP, "걸어도 병법치는 그대로")
		assert.InDelta(t, base+x.Float("hit_bonus"), h.hitChance("m", "E", ""), 1e-9, "기습은 실제로 걸은 칸")
	})

	t.Run("D-march-4", func(t *testing.T) {
		x := v6Expect(t, "D-march-4")
		for _, withAura := range []bool{false, true} {
			v := x.Sub(map[bool]string{false: "slowed", true: "slowed_with_aura"}[withAura])
			h := v6Arena(t)
			h.place("m", v6Unit{X: 1, Y: 6, Stats: leader, Traits: []string{"march"}})
			if withAura {
				h.place("P", v6Unit{X: 1, Y: 5, Traits: []string{"forced_march"}})
			}
			h.place("R", v6Unit{Side: "enemy", Class: "archer", X: 1, Y: 9, Traits: []string{"spell_slowness"}})
			h.sure()
			v6dShotInEnemyTurn(t, h, "R", "m")
			h.setMP("m", x.Int("mp"))
			assert.Equal(t, v.Ints("speed"), v6dStatus(h, "m", "speed"))
			assert.Equal(t, v.Int("farthest"), v6dFarthest(h, "m", 1, 0))
		}
	})
}

func TestV6D_SpellSlowness(t *testing.T) {
	t.Run("D-spell_slowness-1", func(t *testing.T) {
		x := v6Expect(t, "D-spell_slowness-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"spell_slowness"}})
		v6dCaster(h, "c", 2, 9, "fire", "spell_slowness")
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 5, Y: 9})
		h.sure()
		h.attack("a", "E")
		h.skill("c", "scorch", "E2")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "E", "speed"), "사격")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "E2", "speed"), "공격 책략")
		h.endSide()
		assert.Equal(t, x.Int("slowed_farthest"), v6dFarthest(h, "E", 1, 0))
		h.endSide()
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		assert.Equal(t, x.Int("recovered_farthest"), v6dFarthest(h, "E", 1, 0))

		m := v6Arena(t)
		m.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"spell_slowness"}})
		m.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		m.sure()
		m.pin(rollHit, 99)
		bs := m.blows(m.attack("a", "E"), "a", "E")
		require.Len(t, bs, 1)
		require.True(t, bs[0].Miss)
		assert.Equal(t, x.Ints("miss_speed"), v6dStatus(m, "E", "speed"), "빗나가면 없음")
	})

	t.Run("D-spell_slowness-2", func(t *testing.T) {
		x := v6Expect(t, "D-spell_slowness-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"spell_slowness", "spell_slowness_2"}})
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		h.attack("a", "E")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "E", "speed"))
		h.endSide()
		assert.Equal(t, x.Int("slowed_farthest"), v6dFarthest(h, "E", 1, 0))
	})

	t.Run("D-spell_slowness-3", func(t *testing.T) {
		x := v6Expect(t, "D-spell_slowness-3")
		lv := []string{"spell_slowness", "spell_slowness_2", "suppressing_shot_xhy", "status_double"}
		h := v6Arena(t)
		h.place("a1", v6Unit{Class: "archer", X: 2, Y: 2, Traits: lv})
		h.place("a2", v6Unit{Class: "archer", X: 2, Y: 6, Traits: lv})
		v6dCaster(h, "c", 2, 10, "fire", "spell_slowness", "status_double")
		h.place("E1", v6Unit{Side: "enemy", X: 4, Y: 2})
		h.place("E2", v6Unit{Side: "enemy", X: 4, Y: 6, Traits: []string{"strict_order"}})
		h.place("E3", v6Unit{Side: "enemy", X: 5, Y: 10})
		h.sure()
		h.attack("a1", "E1")
		h.attack("a2", "E2")
		h.skill("c", "scorch", "E3")
		for id, k := range map[string]string{"E1": "summed", "E2": "strict_order", "E3": "spell_extended"} {
			assert.Equal(t, x.Sub("speed").Ints(k), v6dStatus(h, id, "speed"), id)
		}
	})
}

// v6dSuppressField places the target of a suppressing shot at (5,6), three cells east of the archer at
// (2,6), with the units named around it.
func v6dSuppressField(h *v6H, around map[string][2]int, traits map[string][]string) {
	h.place("E0", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: traits["E0"]})
	for id, p := range around {
		h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1], Traits: traits[id]})
	}
}

func TestV6D_SuppressShot(t *testing.T) {
	t.Run("D-suppress_shot-1", func(t *testing.T) {
		x := v6Expect(t, "D-suppress_shot-1")
		h := v6Arena(t)
		h.place("s", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppress_shot"}})
		v6dSuppressField(h, map[string][2]int{"N": {5, 5}, "E": {6, 6}, "S": {5, 7}, "C": {6, 7}}, nil)
		h.place("A", v6Unit{X: 4, Y: 6})
		h.sure()
		r := h.attack("s", "E0")
		speed := x.Sub("speed")
		for _, id := range speed.Keys() {
			assert.Equal(t, speed.Ints(id), v6dStatus(h, id, "speed"), id)
		}
		assert.Len(t, h.blows(r, "s", ""), x.Int("blows"), "주변 피해 없음")
	})

	t.Run("D-suppress_shot-2", func(t *testing.T) {
		x := v6Expect(t, "D-suppress_shot-2")
		m := v6Arena(t)
		m.place("s", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppress_shot"}})
		v6dSuppressField(m, map[string][2]int{"N": {5, 5}}, nil)
		m.sure()
		m.pin(rollHit, 99)
		bs := m.blows(m.attack("s", "E0"), "s", "E0")
		require.True(t, len(bs) == 1 && bs[0].Miss)
		for _, id := range []string{"E0", "N"} {
			assert.Equal(t, x.Ints("miss_speed"), v6dStatus(m, id, "speed"), id)
		}

		c := v6Arena(t)
		c.place("s", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppress_shot"}})
		c.place("R", v6Unit{Side: "enemy", Class: "archer", X: 2, Y: 9})
		c.place("N", v6Unit{Side: "enemy", X: 3, Y: 9})
		c.sure()
		c.endSide()
		r := c.attack("R", "s")
		require.Len(t, c.blows(r, "s", "R"), 1, "s strikes back")
		for _, id := range []string{"R", "N"} {
			assert.Equal(t, x.Ints("counter_speed"), v6dStatus(c, id, "speed"), id)
		}
	})

	t.Run("D-suppress_shot-3", func(t *testing.T) {
		x := v6Expect(t, "D-suppress_shot-3")
		h := v6Arena(t)
		h.place("s", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppress_shot", "spell_slowness", "spell_slowness_2"}})
		v6dSuppressField(h, map[string][2]int{"N": {5, 5}, "O": {6, 6}}, map[string][]string{"O": {"strict_order"}})
		h.sure()
		h.attack("s", "E0")
		speed := x.Sub("speed")
		for _, id := range speed.Keys() {
			assert.Equal(t, speed.Ints(id), v6dStatus(h, id, "speed"), id)
		}
	})
}

func TestV6D_SuppressingShotXhy(t *testing.T) {
	t.Run("D-suppressing_shot_xhy-1", func(t *testing.T) {
		x := v6Expect(t, "D-suppressing_shot_xhy-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppressing_shot_xhy"}})
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		h.attack("a", "E")
		assert.Equal(t, x.Ints("speed"), v6dStatus(h, "E", "speed"))
		h.endSide()
		assert.Equal(t, x.Int("slowed_farthest"), v6dFarthest(h, "E", 1, 0))
	})

	t.Run("D-suppressing_shot_xhy-2", func(t *testing.T) {
		x := v6Expect(t, "D-suppressing_shot_xhy-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppressing_shot_xhy", "spell_slowness"}})
		v6dCaster(h, "c", 2, 9, "fire", "suppressing_shot_xhy")
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 5, Y: 9})
		h.sure()
		h.attack("a", "E")
		h.skill("c", "scorch", "E2")
		assert.Equal(t, x.Ints("summed_speed"), v6dStatus(h, "E", "speed"))
		assert.Equal(t, x.Ints("spell_speed"), v6dStatus(h, "E2", "speed"), "저지는 사격만")
	})

	t.Run("D-suppressing_shot_xhy-3", func(t *testing.T) {
		x := v6Expect(t, "D-suppressing_shot_xhy-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"suppressing_shot_xhy", "suppress_shot"}})
		v6dSuppressField(h, map[string][2]int{"Up": {5, 5}, "Plain": {6, 6}}, nil)
		h.status("Up", "speed", 3, x.Int("enemy_haste"))
		h.sure()
		h.attack("a", "E0")
		speed := x.Sub("speed")
		for _, id := range speed.Keys() {
			assert.Equal(t, speed.Ints(id), v6dStatus(h, id, "speed"), id)
		}
	})

	t.Run("D-suppressing_shot_xhy-4", func(t *testing.T) {
		x := v6Expect(t, "D-suppressing_shot_xhy-4")
		dep := &v6Unit{Class: "archer", Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"suppressing_shot_xhy"}}
		h := v6Arena(t)
		h.place("m", v6Unit{X: 5, Y: 2, Deputy: dep})
		h.place("r", v6Unit{Class: "archer", X: 2, Y: 8, Deputy: dep})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 2})
		h.place("F", v6Unit{Side: "enemy", X: 4, Y: 8})
		h.sure()
		require.Contains(t, h.traitsOf("m"), "suppressing_shot_xhy", "부관이 저지를 나눈다")
		h.attack("m", "E")
		h.attack("r", "F")
		assert.Equal(t, x.Ints("melee_leader_speed"), v6dStatus(h, "E", "speed"), "주장 부대가 근접이면 Needs ranged 불충족")
		assert.Equal(t, x.Ints("ranged_leader_speed"), v6dStatus(h, "F", "speed"))
	})
}

func TestV6D_Lure(t *testing.T) {
	t.Run("D-lure-1", func(t *testing.T) {
		x := v6Expect(t, "D-lure-1")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"breakthrough", "lure"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		for id, p := range map[string][2]int{"N1": {8, 6}, "N2": {7, 5}, "N3": {7, 7}, "N4": {8, 7}} {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1]})
		}
		h.sure()
		B := h.baseWithout("A", "E", "", func(f *v6H) { f.forget("A", "breakthrough", "lure") })
		r := h.attack("A", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "A", "E").Damage)
		assert.Equal(t, x.Ints("pushed_to"), []int{h.unit("E").X, h.unit("E").Y})
		speed := x.Sub("speed")
		for _, id := range speed.Keys() {
			assert.Equal(t, speed.Ints(id), v6dStatus(h, id, "speed"), id)
		}
	})

	t.Run("D-lure-2", func(t *testing.T) {
		x := v6Expect(t, "D-lure-2")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"breakthrough", "lure"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("W", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		B := h.baseWithout("A", "E", "", func(f *v6H) { f.forget("A", "breakthrough", "lure") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("blocked_k")))
		r := h.attack("A", "E")
		assert.Equal(t, v6Floor(B, x.Float("blocked_k")), v6dOne(t, h, r, "A", "E").Damage, "밀 수 없으면 +0.25")
		assert.Equal(t, x.Ints("blocked_at"), []int{h.unit("E").X, h.unit("E").Y})
		for _, id := range []string{"E", "W"} {
			assert.Equal(t, x.Ints("none"), v6dStatus(h, id, "speed"), id)
		}

		g := v6Arena(t)
		g.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"lure"}})
		g.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		g.sure()
		g.attack("A", "E")
		assert.Equal(t, x.Ints("none"), v6dStatus(g, "E", "speed"), "밀 수단 없음")
	})

	t.Run("D-lure-3", func(t *testing.T) {
		x := v6Expect(t, "D-lure-3")
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"breakthrough", "lure", "spell_slowness", "spell_slowness_2"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("N1", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.place("N2", v6Unit{Side: "enemy", X: 7, Y: 5, Traits: []string{"strict_order"}})
		h.sure()
		h.attack("A", "E")
		require.Equal(t, x.Ints("pushed_to"), []int{h.unit("E").X, h.unit("E").Y})
		speed := x.Sub("speed")
		for _, id := range speed.Keys() {
			assert.Equal(t, speed.Ints(id), v6dStatus(h, id, "speed"), id)
		}
	})
}
