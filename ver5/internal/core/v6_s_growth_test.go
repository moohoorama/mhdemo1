
package core

// 영역 S 1~3절: 특성치, 학습·강화, 무료 특성. 기대값은 testdata/v6/expected-S.json.
//   go test -tags v6s ./internal/core -run 'TestV6S_(Points|Learning|FreeTraits)' -v

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestV6S_Points(t *testing.T) {
	t.Run("S-1-1", func(t *testing.T) {
		x := v6Expect(t, "S-1-1")
		e := v6sGame(t, v6StoryData(t))
		for _, id := range []string{"guanyu", "zhangfei"} {
			v6sOnce(e, "c01-o-join-"+id)
		}
		pts := x.Sub("points")
		for _, id := range pts.Keys() {
			o := e.char(id)
			require.NotNil(t, o, id)
			assert.Equal(t, x.Int("level"), o.Level, id)
			assert.Equal(t, pts.Int(id), o.Points, id)
		}
	})

	t.Run("S-1-2", func(t *testing.T) {
		x := v6Expect(t, "S-1-2")
		e := v6sGame(t, v6StoryData(t))
		v6sOnce(e, "c22-join-yiji")
		yi := e.char("yiji")
		require.NotNil(t, yi)
		assert.Equal(t, x.Sub("yiji").Int("level"), yi.Level)
		assert.Equal(t, x.Sub("yiji").Int("points"), yi.Points, "40 × 100 − 2 × 1000")

		d := v6StoryData(t)
		d.Nodes = append(slices.Clone(d.Nodes), content.Node{ID: "v6s-join-jianyong", Kind: "join", Character: "jianyong", Next: "c07-battle"})
		d.Campaign.Start = "v6s-join-jianyong"
		g := New(d, 1)
		jy := g.char("jianyong")
		require.NotNil(t, jy)
		assert.Equal(t, x.Sub("jianyong").Int("level"), jy.Level)
		assert.Equal(t, x.Sub("jianyong").Int("points"), jy.Points, "13 × 100")
	})

	t.Run("S-1-3", func(t *testing.T) {
		x := v6Expect(t, "S-1-3")
		e := v6sGame(t, v6StoryData(t))
		e.state.Away = append(e.state.Away, Character{ID: "jianyong", Def: "jianyong", Class: "archer", Level: 20, Points: 400, Left: 5,
			Equipment: map[string]string{}, Learned: []string{}})
		back := v6sWelcome(e, "jianyong", 9)
		assert.Equal(t, x.Sub("away").Int("level"), back.Level, "20 + 놓친 6")
		assert.Equal(t, x.Sub("away").Int("points"), back.Points, "400 + 600, 시작 점수 없음")

		lb := e.char("liubei")
		lb.Level, lb.Points = 10, 250
		v6sJoinAt(e, "liubei", 15)
		assert.Equal(t, x.Sub("joinat").Int("level"), lb.Level)
		assert.Equal(t, x.Sub("joinat").Int("points"), lb.Points, "250 + 5 × 100")

		before := lb.Points
		v6sGainXP(e, "liubei", XPPerLevel)
		assert.Equal(t, x.Sub("levelup").Int("level"), lb.Level)
		assert.Equal(t, x.Sub("levelup").Int("gain"), lb.Points-before)
	})

	t.Run("S-1-4", func(t *testing.T) {
		x := v6Expect(t, "S-1-4")
		e, err := NewAtWith(v6StoryData(t), 1, "c30r-battle", "normal", Start{Level: 30, ExactLevel: true})
		require.NoError(t, err)
		n := 0
		for _, id := range keys(e.charIDs) {
			o := e.char(id)
			if o.Temp || o.Dead || !e.def(o).Playable {
				continue
			}
			n++
			assert.Equal(t, x.Int("level"), o.Level, id)
			assert.Equal(t, x.Int("points"), o.Points, "%s: P × 30", id)
			assert.Equal(t, v6sSorted(x.Strs("learned")), v6sSorted(o.Learned), id)
		}
		require.NotZero(t, n, "the waypoint has player officers")
	})

	t.Run("S-1-5", func(t *testing.T) {
		x := v6Expect(t, "S-1-5")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "guards", Level: 40, X: 5, Y: 6})
		require.Equal(t, x.Int("start"), h.char("a").Points, "P × 40")
		v6sOpenWindow(h, "a")
		after, open := x.Ints("points_after"), v6sBools(x, "window_open_after")
		for i, tr := range []string{"diagonal", "counter_art", "deputy_appoint", "formation_guard"} {
			require.NoError(t, v6sLearn(h, "a", tr), "buy %d: %s", i+1, tr)
			assert.Equal(t, after[i], h.char("a").Points, "after %s", tr)
			assert.Equal(t, open[i], v6sWindowOpen(h, "a"), "window after %s", tr)
		}
		err := v6sLearn(h, "a", "iron_armor")
		assert.Equal(t, x.Bool("fifth_refused"), err != nil, "fifth purchase: %v", err)
	})
}

func TestV6S_Learning(t *testing.T) {
	t.Run("S-2-1", func(t *testing.T) {
		x := v6Expect(t, "S-2-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "guards", Level: 40, X: 5, Y: 6})
		cost := x.Sub("cost")
		for _, tr := range cost.Keys() {
			assert.Equal(t, cost.Int(tr), h.e.TraitCost("a", tr), "TraitCost %s", tr)
		}
		for _, tr := range x.Strs("zero") {
			_, ok := h.e.data.Traits[tr]
			assert.True(t, ok, "%s stays in the data", tr)
			assert.Zero(t, h.e.TraitCost("a", tr), "equipment-only %s", tr)
		}
		c := x.Sub("carry")
		h.char("a").Points = c.Int("start")
		v6sOpenWindow(h, "a")
		after, open := c.Ints("after"), v6sBools(c, "open")
		for i, tr := range []string{"diagonal", "counter_art"} {
			require.NoError(t, v6sLearn(h, "a", tr), tr)
			assert.Equal(t, after[i], h.char("a").Points, tr)
			assert.Equal(t, open[i], v6sWindowOpen(h, "a"), "window after %s", tr)
		}
	})

	t.Run("S-2-2", func(t *testing.T) {
		x := v6Expect(t, "S-2-2")
		h := v6Arena(t)
		h.e.state.XPPct = 0
		h.KeepLearning = true
		h.place("a", v6Unit{Class: "light_infantry", Level: 9, X: 5, Y: 6})
		assert.Equal(t, x.Int("points_at_9"), h.char("a").Points, "P × 9")
		assert.NotEmpty(t, h.e.Learnable("a"), "something is learnable at 9")
		assert.Equal(t, x.Bool("can_learn_at_9"), v6sAffords(h.e, "a"), "9레벨에서 살 수 있는가")
		v6sGainXP(h.e, "a", XPPerLevel)
		assert.Equal(t, x.Int("level_after"), h.char("a").Level)
		assert.Equal(t, x.Int("points_at_10"), h.char("a").Points)
		assert.Equal(t, x.Bool("window_at_10"), v6sWindowOpen(h, "a"), "레벨업 학습 알림")
	})

	t.Run("S-2-3", func(t *testing.T) {
		x := v6Expect(t, "S-2-3")
		setups := []struct {
			name, class string
			level       int
			learned     []string
		}{
			{"li19", "light_infantry", 19, []string{"counter_art"}},
			{"hi20", "heavy_infantry", 20, []string{"counter_art", "formation_guard"}},
			{"gu40", "guards", 40, []string{"formation_guard"}},
			{"or20", "orator", 20, []string{"weaken"}},
			{"di40", "diplomat", 40, []string{"weaken"}},
			{"di40b", "diplomat", 40, []string{"weaken", "weaken_2"}},
		}
		require.Len(t, x.Keys(), len(setups))
		for _, s := range setups {
			v := x.Sub(s.name)
			h := v6Arena(t)
			h.place("a", v6Unit{Class: s.class, Level: s.level, X: 5, Y: 6, Traits: s.learned})
			got := h.e.Learnable("a")
			for _, tr := range v.Strs("has") {
				assert.Contains(t, got, tr, "%s learnable", s.name)
			}
			for _, tr := range v.Strs("lacks") {
				assert.NotContains(t, got, tr, "%s not learnable", s.name)
			}
		}
	})

	t.Run("S-2-4", func(t *testing.T) {
		x := v6Expect(t, "S-2-4")
		d := v6Base(t)
		cat := v6sCatalog(t)
		total, learnable, nonLearnable, mismatches := 0, 0, 0, 0
		seen := map[string]bool{}
		for _, tr := range cat.Traits {
			for _, st := range tr.Stages {
				total++
				seen[st.ID] = true
				if st.Learnable {
					learnable++
				} else {
					nonLearnable++
				}
				dt, ok := d.Traits[st.ID]
				switch {
				case !ok:
					mismatches++
					t.Logf("missing trait %s", st.ID)
				case dt.Cost != st.Cost:
					mismatches++
					t.Logf("%s cost %d, catalog %d", st.ID, dt.Cost, st.Cost)
				case st.Learnable && dt.MinClassTier != st.MinTier:
					mismatches++
					t.Logf("%s MinClassTier %d, catalog %d", st.ID, dt.MinClassTier, st.MinTier)
				}
			}
		}
		for id := range d.Traits {
			if !seen[id] {
				mismatches++
				t.Logf("trait %s is in no catalog stage", id)
			}
		}
		assert.Equal(t, x.Int("stages_total"), total, "catalog stages")
		assert.Equal(t, x.Int("learnable"), learnable)
		assert.Equal(t, x.Int("non_learnable"), nonLearnable)
		assert.Equal(t, x.Int("mismatches"), mismatches, "traits.json against catalog (see log)")

		// D-202 식을 데이터 병종 Pool로 다시 계산한다.
		lowest := map[string]int{}
		for _, cl := range d.Classes {
			if cl.Deprecated {
				continue
			}
			for _, t1 := range cl.Pool {
				g := d.TraitGroup(t1)
				if v, ok := lowest[g]; !ok || cl.Tier < v {
					lowest[g] = cl.Tier
				}
			}
		}
		formula := 0
		for id, tr := range d.Traits {
			if tr.Cost <= 0 {
				continue
			}
			want := 0
			switch {
			case tr.Stage >= 2:
				want = min(2, lowest[d.TraitGroup(id)]+tr.Stage-1)
			case id == "deputy_appoint":
				want = 1
			case id == "extra_sub_slot":
				want = 2
			}
			if tr.MinClassTier != want {
				formula++
				t.Logf("formula: %s MinClassTier %d, D-202 gives %d", id, tr.MinClassTier, want)
			}
		}
		assert.Equal(t, x.Int("formula_mismatches"), formula, "D-202 recomputed (see log)")
		ex := x.Sub("examples")
		for _, id := range ex.Keys() {
			assert.Equal(t, ex.Int(id), d.Traits[id].MinClassTier, "MinClassTier %s", id)
		}
	})

	t.Run("S-2-5", func(t *testing.T) {
		x := v6Expect(t, "S-2-5")
		d := v6Base(t)
		_, ok := d.Traits["rapid_growth"]
		assert.Equal(t, x.Bool("rapid_growth_exists"), ok)
		users := 0
		for _, tr := range d.Traits {
			if tr.Effects["trait_discount"] != 0 {
				users++
			}
		}
		assert.Equal(t, x.Int("trait_discount_users"), users)
		it := d.Items["manual_rapid_growth"]
		assert.Equal(t, x.Str("manual_rapid_growth_trait"), it.Trait)
		assert.Equal(t, x.Int("manual_rapid_growth_price"), it.Price)
	})
}

func TestV6S_FreeTraits(t *testing.T) {
	t.Run("S-3-1", func(t *testing.T) {
		x := v6Expect(t, "S-3-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "light_infantry", Level: 10, X: 5, Y: 6})
		assert.Equal(t, x.Strs("traits"), h.traitsOf("a"))
		assert.Contains(t, h.skillsOf("a"), x.Str("skill"))
		assert.Equal(t, v6sSorted(x.Strs("learned")), v6sSorted(h.char("a").Learned), "not stored")
	})

	t.Run("S-3-2", func(t *testing.T) {
		x := v6Expect(t, "S-3-2")
		want := map[string]string{}
		f := x.Sub("free")
		for _, k := range f.Keys() {
			want[k] = f.Str(k)
		}
		assert.Equal(t, want, v6sFree(t))
	})

	t.Run("S-3-3", func(t *testing.T) {
		x := v6Expect(t, "S-3-3")
		for _, class := range x.Keys() {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: class, Level: 40, X: 5, Y: 6})
			assert.Equal(t, v6sSorted(x.Strs(class)), v6sSorted(h.traitsOf("a")), class)
		}
	})

	t.Run("S-3-4", func(t *testing.T) {
		x := v6Expect(t, "S-3-4")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "heavy_infantry", Level: 20, X: 5, Y: 6})
		h.char("a").Points = 1000
		got := h.e.Learnable("a")
		assert.NotContains(t, got, x.Str("learnable_lacks"))
		assert.Contains(t, got, x.Str("learnable_has"))
		v6sOpenWindow(h, "a")
		require.NoError(t, v6sLearn(h, "a", x.Str("learnable_has")))
		assert.Equal(t, x.Int("points_after"), h.char("a").Points)
		assert.Contains(t, h.traitsOf("a"), x.Str("traits_has"))
		assert.NotContains(t, h.traitsOf("a"), x.Str("traits_lacks"))
	})

	t.Run("S-3-5", func(t *testing.T) {
		x := v6Expect(t, "S-3-5")
		e := v6sGame(t, v6StoryData(t))
		require.Nil(t, e.char("gaoshun"), "고순 is not in the party at the start")
		o := v6sNewOfficer(e, "gaoshun", 45)
		assert.Equal(t, x.Str("class"), o.Class)
		assert.Equal(t, x.Strs("line"), e.data.ClassLine(o.Class))
		assert.Equal(t, x.Int("points"), o.Points, "P × 45")
		assert.Equal(t, v6sSorted(x.Strs("learned")), v6sSorted(o.Learned))
		assert.Contains(t, e.traits(o), x.Str("has_trait"), "free trait of the line")
		got := e.Learnable("gaoshun")
		for _, tr := range x.Strs("learnable_has") {
			assert.Contains(t, got, tr)
		}
		for _, tr := range x.Strs("learnable_lacks") {
			assert.NotContains(t, got, tr)
		}
	})

	t.Run("S-3-7", func(t *testing.T) {
		x := v6Expect(t, "S-3-7")
		k := x.Float("k")
		require.Equal(t, x.Int("at100"), v6Floor(100, k))
		marine := v6Unit{Class: "marine", Level: 30}
		_, B := v6sTorrent(t, v6sNoSwimWard, marine)
		got, _ := v6sTorrent(t, nil, marine)
		assert.Equal(t, v6Floor(B, k), got, "B %v", B)
	})

	t.Run("S-3-8", func(t *testing.T) {
		x := v6Expect(t, "S-3-8")
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 30, X: 2, Y: 2})
		h.place("e", v6Unit{Side: "enemy", Level: 30, X: 9, Y: 6})
		h.setMP("e", h.stats("e").MaxMP)
		h.sure()
		h.endSide()
		assert.Contains(t, h.skillsOf("e"), x.Str("skill"), "적의 무료 대비")
		_, err := h.try(Command{Kind: "skill", Actor: "e", Skill: x.Str("skill"), Target: "e"})
		require.NoError(t, err, "적이 대비를 쓴다")
		for _, stat := range []string{"defense", "mind"} {
			want := x.Ints(stat)
			st := h.statusOf("e", stat)
			assert.Equal(t, want, []int{st.Turns, st.Value}, stat)
		}
	})

	t.Run("S-3-6", func(t *testing.T) {
		x := v6Expect(t, "S-3-6")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "royal_guard", Level: 40, X: 5, Y: 6,
			Deputy: &v6Unit{Class: "outlaw", Stats: [6]int{10, 10, 10, 10, 10, 10}}})
		assert.Equal(t, x.Strs("leader_traits"), h.traitsOf("a"))
		h.place("n", v6Unit{Side: "enemy", Class: "light_infantry", Level: 20, X: 9, Y: 6})
		own := []string{"brace_prep"}
		h.char("n").TraitsOverride = &own
		assert.Equal(t, x.Strs("npc_traits"), h.traitsOf("n"))
	})
}

// v6sLevels turns expect keys ("15") into ints in order.
func v6sLevels(t testing.TB, x v6X) []int {
	t.Helper()
	var out []int
	for _, k := range x.Keys() {
		n, err := strconv.Atoi(k)
		require.NoError(t, err)
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}
