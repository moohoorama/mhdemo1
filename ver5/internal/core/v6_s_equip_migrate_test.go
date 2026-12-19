
package core

// 영역 S 11·12절: 장비 조율, 저장 이관.
//   go test -tags v6s ./internal/core -run 'TestV6S_(Equipment|Migration)' -v

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestV6S_Equipment(t *testing.T) {
	t.Run("S-11-1", func(t *testing.T) {
		x := v6Expect(t, "S-11-1")
		d := v6Base(t)
		eq := x.Sub("equipment")
		for _, id := range eq.Keys() {
			e, ok := d.Equipment[id]
			if assert.True(t, ok, "equipment %s", id) {
				assert.Equal(t, eq.Strs(id), append([]string{}, e.Traits...), id)
			}
		}
	})

	t.Run("S-11-2", func(t *testing.T) {
		x := v6Expect(t, "S-11-2")
		for _, item := range x.Keys() {
			w := x.Sub(item)
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, X: 5, Y: 6, Equip: []string{item}})
			got := h.skillsOf("a")
			for _, s := range w.Strs("has") {
				assert.Contains(t, got, s, item)
			}
			for _, s := range w.Strs("lacks") {
				assert.NotContains(t, got, s, item)
			}
		}
	})

	t.Run("S-11-3", func(t *testing.T) {
		x := v6Expect(t, "S-11-3")
		d := v6Base(t)
		for _, id := range x.Strs("equip_only") {
			tr, ok := d.Traits[id]
			if assert.True(t, ok, "%s stays", id) {
				assert.Zero(t, tr.Cost, "%s is equipment-only", id)
			}
		}
		for _, id := range []string{"palm_wind_2", "crush_2"} {
			w := x.Sub(id)
			want := map[string]float64{}
			for _, k := range w.Keys() {
				want[k] = w.Float(k)
			}
			assert.Equal(t, want, d.Traits[id].Effects, "%s effects", id)
		}
		for _, id := range x.Strs("requires_empty") {
			assert.Empty(t, d.Traits[id].Requires, "%s Requires", id)
		}
		sr := x.Sub("skill_requires")
		for _, id := range sr.Keys() {
			assert.Equal(t, sr.Strs(id), v6sSorted(d.Skills[id].Requires), "skill %s Requires", id)
		}
	})

	t.Run("S-11-5", func(t *testing.T) {
		x := v6Expect(t, "S-11-5")
		k := x.Float("k")
		require.Equal(t, x.Int("at100"), v6Floor(100, k))
		shot := func(strip bool) (int, float64) {
			h := v6Arena(t)
			if strip {
				tr := h.e.data.Traits["ranged_ward_2"]
				tr.Effects = map[string]float64{}
				h.e.data.Traits["ranged_ward_2"] = tr
			}
			h.place("a", v6Unit{Class: "archer", Level: 30, X: 5, Y: 6, Stats: [6]int{50, 53, 50, 50, 50, 50}}) // B×0.7이 정수에 걸리지 않게
			h.place("d", v6Unit{Side: "enemy", Level: 30, X: 7, Y: 6, Equip: []string{"mirror_armor"}})
			h.sure()
			raw := h.rawDamage("a", "d", "")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.NotEmpty(t, bs)
			return bs[0].Damage, raw
		}
		_, B := shot(true)
		got, _ := shot(false)
		assert.Equal(t, v6Floor(B, k), got, "B %v", B)
	})

	t.Run("S-11-4", func(t *testing.T) {
		x := v6Expect(t, "S-11-4")
		weak := [6]int{10, 10, 10, 10, 10, 10}
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", Level: 30, X: 5, Y: 6, Deputy: &v6Unit{Level: 30, Stats: weak, Equip: []string{"tactics_primer"}}})
		h.place("b", v6Unit{Class: "archer", Level: 30, X: 2, Y: 2, Deputy: &v6Unit{Level: 30, Stats: weak, Traits: []string{"exhort"}}})
		for _, s := range x.Strs("equip_deputy_lacks") {
			assert.NotContains(t, h.skillsOf("a"), s, "부관 장비의 독려")
		}
		for _, s := range x.Strs("learned_deputy_has") {
			assert.Contains(t, h.skillsOf("b"), s, "부관이 배운 독려")
		}
	})
}

// v6sOldSave is a ver5 (rules-15) save of a new campaign with 유비 as 12.3절 has him (in a class his level reaches).
func v6sOldSave(t *testing.T, d *content.Data) State {
	t.Helper()
	return v6sOldState(t, v6sGame(t, d).Snapshot())
}

// v6sOldSaveAt is the same save made at a battle waypoint (a checkpoint may be kept there).
func v6sOldSaveAt(t *testing.T, d *content.Data, node string) State {
	t.Helper()
	e, err := NewAtWith(d, 1, node, "normal", Start{})
	require.NoError(t, err)
	e.state.Learning = nil
	return v6sOldState(t, e.Snapshot())
}

func v6sOldState(t *testing.T, s State) State {
	t.Helper()
	s.Rules = "rules-15"
	i := slices.IndexFunc(s.Characters, func(c Character) bool { return c.ID == "liubei" })
	require.GreaterOrEqual(t, i, 0)
	lb := &s.Characters[i]
	lb.Class, lb.Level, lb.Points = "heavy_infantry", 25, 300
	lb.Learned = []string{"brace_prep", "exhort", "exhort_2", "chivalry", "deputy_appoint", "benevolence"}
	return s
}

func v6sAddOfficer(s *State, id, class string, level, points int, learned ...string) {
	s.Characters = append(s.Characters, Character{ID: id, Def: id, Class: class, Level: level, Points: points,
		Learned: append([]string{}, learned...), Equipment: map[string]string{}})
}

func v6sCharIn(cs []Character, id string) *Character {
	for i := range cs {
		if cs[i].ID == id {
			return &cs[i]
		}
	}
	return nil
}

func TestV6S_Migration(t *testing.T) {
	t.Run("S-12-1", func(t *testing.T) {
		x := v6Expect(t, "S-12-1")
		d := v6StoryData(t)
		e, err := v6sOpenSave(d, v6sOldSave(t, d))
		require.NoError(t, err)
		lb := e.char("liubei")
		assert.Equal(t, x.Strs("learned"), lb.Learned)
		assert.Equal(t, x.Int("points"), lb.Points)
		assert.Equal(t, x.Str("rules"), e.Snapshot().Rules)
	})

	t.Run("S-12-2", func(t *testing.T) {
		x := v6Expect(t, "S-12-2")
		d := v6StoryData(t)
		s := v6sOldSave(t, d)
		s.Away = append(s.Away,
			Character{ID: "jianyong", Def: "jianyong", Class: "repeating_crossbow", Level: 45, Points: 50, Left: 30,
				Learned: []string{"aim_prep", "aim_prep_2", "aim_prep_3", "snipe_prep"}, Equipment: map[string]string{}},
			Character{ID: "ganning", Def: "ganning", Class: "marine", Level: 40, Points: 0, Left: 30,
				Learned: []string{"water_footing"}, Equipment: map[string]string{}})
		e, err := v6sOpenSave(d, s)
		require.NoError(t, err)
		for _, id := range x.Keys() {
			w, o := x.Sub(id), v6sCharIn(e.state.Away, id)
			if !assert.NotNil(t, o, "away %s", id) {
				continue
			}
			assert.Equal(t, v6sList(w, "learned"), append([]string{}, o.Learned...), id)
			assert.Equal(t, w.Int("points"), o.Points, id)
		}
	})

	t.Run("S-12-3", func(t *testing.T) {
		x := v6Expect(t, "S-12-3")
		d := v6StoryData(t)
		s := v6sOldSaveAt(t, d, "c01-battle")
		v6sAddOfficer(&s, "zhaoyun", "royal_guard", 40, 0, "accuracy_up", "heaven_mandate", "dash_2", "rapid_growth", "hit_root")
		cp := copyOf(s)
		s.Checkpoint = &cp
		e, err := v6sOpenSave(d, s)
		require.NoError(t, err)
		assert.Equal(t, x.Int("main_liubei"), e.char("liubei").Points)
		snap := e.Snapshot()
		if assert.NotNil(t, snap.Checkpoint) {
			assert.Equal(t, x.Int("checkpoint_liubei"), v6sCharIn(snap.Checkpoint.Characters, "liubei").Points)
		}
		g := x.Sub("zhaoyun")
		assert.Equal(t, v6sList(g, "learned"), append([]string{}, e.char("zhaoyun").Learned...))
		assert.Equal(t, g.Int("points"), e.char("zhaoyun").Points)
		again, err := v6sOpenSave(d, snap)
		require.NoError(t, err)
		assert.Equal(t, x.Int("reopen_liubei"), again.char("liubei").Points, "이관은 한 번")
	})

	t.Run("S-12-4", func(t *testing.T) {
		x := v6Expect(t, "S-12-4")
		d := v6StoryData(t)
		s := v6sOldSave(t, d)
		v6sAddOfficer(&s, "gaoshun", "pikeman", 30, 0)
		v6sAddOfficer(&s, "wulan", "chariot", 45, 0)
		v6sAddOfficer(&s, "zhangfei", "royal_guard", 40, 0, "chain")
		e, err := v6sOpenSave(d, s)
		require.NoError(t, err)
		for _, id := range []string{"gaoshun", "wulan"} {
			w := x.Sub(id)
			assert.Equal(t, w.Str("class"), e.char(id).Class, id)
			assert.Equal(t, w.Int("points"), e.char(id).Points, id)
		}
		zf := x.Sub("zhangfei")
		assert.Equal(t, zf.Bool("chain_kept"), slices.Contains(e.char("zhangfei").Learned, "chain"))
		assert.Equal(t, zf.Int("points"), e.char("zhangfei").Points)
	})
}
