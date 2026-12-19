
package core

// 영역 S 10절: 경험치(준비병법 0, 범위 책략 최대 + 30%, 패기).
//   go test -tags v6s ./internal/core -run 'TestV6S_Experience' -v

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6sXPArena is an arena with experience at the difficulty's own rate (hard: 80%).
func v6sXPArena(t *testing.T) *v6H {
	h := v6Arena(t)
	h.e.state.XPPct = 0
	return h
}

// v6sCrossFoes puts enemies of level 30 at the given cells of the 화진 cross around (7,6).
func v6sCrossFoes(h *v6H, cells ...[2]int) {
	for i, c := range cells {
		h.place([]string{"d1", "d2", "d3"}[i], v6Unit{Side: "enemy", Level: 30, X: c[0], Y: c[1]})
	}
}

var v6sCross = [][2]int{{7, 6}, {7, 5}, {8, 6}}

func TestV6S_Experience(t *testing.T) {
	caster := func(h *v6H, deputy *v6Unit) {
		h.place("a", v6Unit{Class: "scholar", Level: 30, X: 5, Y: 6, Traits: []string{"fire", "spread"}, Deputy: deputy})
		h.setMP("a", h.stats("a").MaxMP)
		h.sure()
	}

	t.Run("S-10-1", func(t *testing.T) {
		x := v6Expect(t, "S-10-1")
		h := v6sXPArena(t)
		caster(h, nil)
		v6sCrossFoes(h, v6sCross[0])
		assert.Equal(t, x.Int("single"), v6sXP(h.skill("a", "scorch", "d1"), "a"), "초열 단일")

		g := v6sXPArena(t)
		caster(g, nil)
		v6sCrossFoes(g, v6sCross...)
		assert.Equal(t, x.Int("area3"), v6sXP(g.skill("a", "fire_array", "d1"), "a"), "화진 3명")
	})

	t.Run("S-10-2", func(t *testing.T) {
		x := v6Expect(t, "S-10-2")
		h := v6sXPArena(t)
		caster(h, nil)
		v6sCrossFoes(h, v6sCross...)
		h.setHP("d1", 1)
		assert.Equal(t, x.Int("area_defeat"), v6sXP(h.skill("a", "fire_array", "d1"), "a"), "격퇴 1 + 피해 2")

		n := v6sXPArena(t)
		caster(n, nil)
		v6sCrossFoes(n, v6sCross...)
		for _, id := range []string{"d1", "d2", "d3"} {
			n.status(id, "ward_magic", 3, 1)
		}
		assert.Equal(t, x.Int("area_none"), v6sXP(n.skill("a", "fire_array", "d1"), "a"), "교변으로 유효 대상 0")

		o := v6sXPArena(t)
		caster(o, nil)
		v6sCrossFoes(o, v6sCross[0])
		assert.Equal(t, x.Int("area_one"), v6sXP(o.skill("a", "fire_array", "d1"), "a"), "범위에 1명")
	})

	t.Run("S-10-3", func(t *testing.T) {
		x := v6Expect(t, "S-10-3")
		h := v6sXPArena(t)
		h.place("a", v6Unit{Class: "archer", Level: 30, X: 5, Y: 6, Traits: []string{"brace_prep"}})
		h.place("d", v6Unit{Side: "enemy", Level: 30, X: 7, Y: 6})
		h.setMP("a", h.stats("a").MaxMP)
		h.sure()
		assert.Equal(t, x.Int("prep"), v6sXP(h.skill("a", "brace", "a"), "a"), "대비 시전")
		r := h.attack("a", "d")
		require.Empty(t, h.blows(r, "d", "a"), "거리 2: 반격 없음")
		assert.Equal(t, x.Int("attack"), v6sXP(r, "a"), "뒤의 일반 공격")
	})

	t.Run("S-10-4", func(t *testing.T) {
		x := v6Expect(t, "S-10-4")
		d := v6Base(t)
		var prep []string
		for id, s := range d.Skills {
			if s.Prep {
				prep = append(prep, id)
			}
		}
		assert.Equal(t, x.Strs("prep"), v6sSorted(prep))
		assert.Equal(t, x.Bool("ambition_prep"), d.Skills["ambition"].Prep)
	})

	t.Run("S-10-5", func(t *testing.T) {
		x := v6Expect(t, "S-10-5")
		weak := [6]int{10, 10, 10, 10, 10, 10}
		h := v6sXPArena(t)
		caster(h, &v6Unit{Level: 30, Stats: weak})
		v6sCrossFoes(h, v6sCross...)
		r := h.skill("a", "fire_array", "d1")
		assert.Equal(t, x.Int("leader"), v6sXP(r, "a"), "주장 80%")
		assert.Equal(t, x.Int("deputy"), v6sXP(r, "a_dep"), "부관 60%")

		g := v6sXPArena(t)
		g.place("b", v6Unit{Class: "light_infantry", Level: 30, X: 2, Y: 2, Deputy: &v6Unit{Level: 30, Stats: weak}})
		g.setMP("b", g.stats("b").MaxMP)
		pr, err := g.try(Command{Kind: "skill", Actor: "b", Skill: "brace", Target: "b"})
		require.NoError(t, err, "무료 대비로 대비를 쓴다")
		assert.Equal(t, x.Int("prep_leader"), v6sXP(pr, "b"))
		assert.Equal(t, x.Int("prep_deputy"), v6sXP(pr, "b_dep"))
	})

	t.Run("S-10-7", func(t *testing.T) {
		x := v6Expect(t, "S-10-7")
		h := v6sXPArena(t)
		caster(h, nil)
		v6sCrossFoes(h, v6sCross...)
		h.learn("d2", "insight")
		r := h.skill("a", "fire_array", "d1")
		for _, b := range h.blows(r, "a", "d2") {
			assert.Equal(t, x.Int("blocked_damage"), b.Damage, "간파가 막은 d2")
		}
		assert.Equal(t, x.Int("xp"), v6sXP(r, "a"), "유효 대상 2명")
	})

	t.Run("S-10-6", func(t *testing.T) {
		x := v6Expect(t, "S-10-6")
		h := v6sXPArena(t)
		h.place("a", v6Unit{Class: "guards", Level: 30, X: 5, Y: 6, Traits: []string{"ambition"}})
		h.setMP("a", h.stats("a").MaxMP)
		h.sure()
		assert.Equal(t, x.Int("ambition_alone"), v6sXP(h.skill("a", "ambition", "a"), "a"), "패기 혼자")

		g := v6sXPArena(t)
		g.place("a", v6Unit{Class: "guards", Level: 30, X: 5, Y: 6, Traits: []string{"ambition", "virtue"}})
		g.place("y", v6Unit{Class: "light_infantry", Level: 30, X: 6, Y: 6})
		g.setMP("a", g.stats("a").MaxMP)
		g.sure()
		assert.Equal(t, x.Int("with_virtue_one_ally"), v6sXP(g.skill("a", "ambition", "a"), "a"), "인덕 전파 1명")
	})
}
