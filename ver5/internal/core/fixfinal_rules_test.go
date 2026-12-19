package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// Rules settled after the final ver6 check that the frozen cases do not reach.
func TestFixFinalRules(t *testing.T) {
	t.Run("an ally's 저격 준비 widens fog vision by the reach it adds (D-750)", func(t *testing.T) {
		vision := func(traits ...string) map[content.Point]bool {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", X: 8, Y: 6, Traits: traits})
			out := map[content.Point]bool{}
			for _, p := range h.e.FogVisionCells() {
				out[p] = true
			}
			return out
		}
		plain, snipe := vision(), vision("snipe_prep")
		for p := range plain {
			assert.True(t, snipe[p], "%v stays in sight", p)
		}
		assert.Greater(t, len(snipe), len(plain), "the reach 저격 adds is seen")
	})

	t.Run("the forecast of a spell cast at a cell counts the 재기 its first blow on the one standing there takes (P-431)", func(t *testing.T) {
		h := v6Arena(t)
		h.place("c", v6Unit{X: 3, Y: 6, Traits: []string{"fire", "spread", "spread_2", "comeback"}})
		h.setMP("c", 60)
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		cast := Command{Kind: "skill", Actor: "c", Skill: "terrain_fire", X: 6, Y: 6}
		before, err := h.e.Preview(cast)
		require.NoError(t, err)
		h.unit("c").Comeback = h.maxHP("c") / 2
		p, err := h.e.Preview(cast)
		require.NoError(t, err)
		require.Greater(t, p.Damage["E"], before.Damage["E"], "재기 raises the forecast")
		r := h.skillAt("c", "terrain_fire", 6, 6)
		bs := v6cLanded(t, h.blows(r, "c", "E"))
		require.Len(t, bs, 1)
		assert.Equal(t, p.Damage["E"], bs[0].Damage, "the forecast is the blow")
	})

	t.Run("저격's reach goes with the shot it was for, a longer range buff stays (P-360)", func(t *testing.T) {
		shoot := func(t *testing.T, before Status) Status {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"snipe_prep"}})
			h.setMP("a", 30)
			h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
			h.sure()
			if before.Turns > 0 {
				h.status("a", "range", before.Turns, before.Value)
			}
			h.skill("a", "snipe", "a")
			require.Positive(t, h.statusOf("a", "range").Value, "저격 lengthens the reach")
			h.attack("a", "E")
			return h.statusOf("a", "range")
		}
		assert.Zero(t, shoot(t, Status{}), "the reach is gone once the shot is made")
		assert.Equal(t, Status{Turns: 3, Value: 2}, shoot(t, Status{Turns: 3, Value: 2}), "원정's reach it merged into stays")
	})

	t.Run("재기 shows as the whole percent of max HP gathered, 100 at most (P-430)", func(t *testing.T) {
		v := UnitView{Unit: Unit{Comeback: 29}, Stats: Stats{MaxHP: 100}}
		assert.Equal(t, 29, v.ComebackPercent())
		v.Comeback, v.Stats.MaxHP = 1, 3
		assert.Equal(t, 33, v.ComebackPercent())
		v.Comeback = 9
		assert.Equal(t, 100, v.ComebackPercent())
		v.Comeback = 0
		assert.Zero(t, v.ComebackPercent())
	})
}
