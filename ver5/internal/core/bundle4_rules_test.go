package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 묶음 4 rules the frozen ver6 cases do not reach (rules-traits.md 1.3·1.4, D-302·D-311).
func TestBundle4Rules(t *testing.T) {
	t.Run("저지 slows on a shot only, 이동속도 저하 on any blow (D-311)", func(t *testing.T) {
		h := v6Arena(t)
		h.place("r", v6Unit{Class: "light_cavalry", X: 3, Y: 2, Traits: []string{"horse_archery", "suppressing_shot_xhy"}})
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 2})
		h.place("s", v6Unit{Class: "light_cavalry", X: 3, Y: 8, Traits: []string{"horse_archery", "suppressing_shot_xhy", "spell_slowness"}})
		h.place("F", v6Unit{Side: "enemy", X: 4, Y: 8})
		h.sure()
		h.attack("r", "E")
		h.attack("s", "F")
		assert.Zero(t, h.statusOf("E", "speed").Value, "a rider's lance blow is no shot: no 저지")
		assert.Equal(t, Status{Turns: 1, Value: -2}, h.statusOf("F", "speed"), "이동속도 저하 alone on the lance blow")
	})

	t.Run("파진 takes the buff before a status spell's own debuff lands", func(t *testing.T) {
		h := v6Arena(t)
		h.place("P", v6Unit{X: 3, Y: 6, Traits: []string{"eight_formation", "break_formation"}})
		h.setMP("P", 80)
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.buff("E", "attack")
		h.skill("P", "eightfold", "E")
		assert.Negative(t, h.statusOf("E", "attack").Value, "the buff is gone and the spell's debuff stays")
		assert.Negative(t, h.statusOf("E", "defense").Value)
	})

	t.Run("a fall in a 요극 sweep heartens the allies around its feller (승세)", func(t *testing.T) {
		// p fells d1, its sweep leaves d3 at 50 and w's assist fells d3: H stands next to w, not to p.
		h := v6Arena(t)
		h.place("p", v6cHalberd())
		h.place("w", v6Unit{X: 4, Y: 7, Traits: []string{"assist"}})
		h.place("H", v6Unit{X: 3, Y: 8, Traits: []string{"victory_surge"}})
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 0}})
		h.sure()
		h.setHP("d3", v6Floor(h.rawDamage("p", "d3", ""), .5)+50)
		h.clearStatus("H")
		r := h.attack("p", "d1")
		require.Equal(t, "w", v6cKiller(r, "d3"), "w's assist fells d3 in the sweep")
		assert.Equal(t, Status{Turns: 1, Value: 20}, h.statusOf("H", "attack"))
	})

	t.Run("유인 and 이동속도 저하 slow the pushed foe once, the foes beside it too (D-302)", func(t *testing.T) {
		h := v6Arena(t)
		h.place("A", v6Unit{X: 5, Y: 6, Traits: []string{"breakthrough", "lure", "spell_slowness", "status_double"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("N", v6Unit{Side: "enemy", X: 7, Y: 5})
		h.sure()
		h.attack("A", "E")
		require.Equal(t, 7, h.unit("E").X, "돌파 pushed E")
		assert.Equal(t, Status{Turns: 3, Value: -2}, h.statusOf("E", "speed"), "one debuff, lengthened by 약화 연장")
		assert.Equal(t, Status{Turns: 3, Value: -2}, h.statusOf("N", "speed"))
	})
}
