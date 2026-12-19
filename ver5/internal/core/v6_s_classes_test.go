
package core

// 영역 S 4~6절: 병종 경로, 일반병 자동 학습표, 장수 배정표(부록 A 스테이지 레벨 포함).
//   go test -tags v6s ./internal/core -run 'TestV6S_(ClassPaths|TroopPlans|Assignments)' -v

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestV6S_ClassPaths(t *testing.T) {
	t.Run("S-4-1", func(t *testing.T) {
		x := v6Expect(t, "S-4-1")
		d := v6Base(t)
		pools := x.Sub("pools")
		for _, c := range pools.Keys() {
			cl, ok := d.Classes[c]
			require.True(t, ok, "class %s", c)
			assert.Equal(t, pools.Strs(c), v6sSorted(cl.Pool), "Pool of %s", c)
		}
		free := v6sFree(t)
		totals := x.Sub("totals")
		for _, end := range totals.Keys() {
			line := d.ClassLine(end)
			groups := map[string]bool{}
			for _, c := range line {
				for _, tr := range d.Classes[c].Pool {
					groups[d.TraitGroup(tr)] = true
				}
			}
			sum := 0
			for g := range groups {
				for _, id := range d.TraitFamily(g) {
					if c := d.Traits[id].Cost; c == 1000 {
						sum += c
					}
				}
			}
			if f := free[line[0]]; f != "" {
				sum -= d.Traits[f].Cost
			}
			assert.Equal(t, totals.Int(end), sum, "path %v", line)
		}
	})

	t.Run("S-4-2", func(t *testing.T) {
		x := v6Expect(t, "S-4-2")
		d := v6Base(t)
		_, ok := d.Classes["chariot"]
		assert.Equal(t, x.Bool("chariot_exists"), ok)
		assert.Equal(t, x.Strs("heavy_infantry_promotes"), d.Classes["heavy_infantry"].Promotes)
		assert.Equal(t, x.Strs("light_infantry_promotes"), d.Classes["light_infantry"].Promotes)
		pk, pc := x.Sub("pikeman"), d.Classes["pikeman"]
		assert.Equal(t, pk.Int("tier"), pc.Tier)
		assert.Equal(t, v6sSorted(pk.Strs("promotes")), v6sSorted(pc.Promotes))
		assert.Equal(t, pk.Floats("bonus"), pc.Bonus[:])
		assert.Equal(t, pk.Int("move"), pc.Move)
		assert.Equal(t, pk.Int("mp_base"), pc.MPBase)
		gb := d.Classes["guards"].Bonus
		assert.Equal(t, x.Floats("guards_bonus"), gb[:])
		assert.Equal(t, x.Strs("pikeman_line"), d.ClassLine("pikeman"))
		pa := x.Sub("promoted_at")
		for _, k := range pa.Keys() {
			lv, _ := strconv.Atoi(k)
			assert.Equal(t, pa.Str(k), d.PromotedAt("gaoshun", "pikeman", lv), "고순 %d레벨", lv)
		}
		var chariot, pike []string
		for id, c := range d.Characters {
			switch c.Class {
			case "chariot":
				chariot = append(chariot, id)
			case "pikeman":
				pike = append(pike, id)
			}
		}
		assert.Equal(t, v6sSorted(x.Strs("chariot_officers")), v6sSorted(chariot))
		assert.Equal(t, x.Strs("pikeman_officers"), v6sSorted(pike))
		n := 0
		if i := d.StageIndex("B42V"); assert.GreaterOrEqual(t, i, 0) {
			st := d.Stages[i]
			for _, sp := range v6sStageSpawns(st) {
				if sp.Class == "chariot" {
					n++
				}
			}
		}
		assert.Equal(t, x.Int("stage42v_chariot"), n)
		b, err := os.ReadFile(filepath.Join(v6sDataDir, "mapeditor.json"))
		require.NoError(t, err)
		assert.Equal(t, x.Bool("mapeditor_chariot"), strings.Contains(string(b), `"chariot"`))
	})

	t.Run("S-4-3", func(t *testing.T) {
		x := v6Expect(t, "S-4-3")
		d := v6Base(t)
		ba := x.Sub("bonus_attack")
		for _, c := range ba.Keys() {
			assert.Equal(t, ba.Float(c), d.Classes[c].Bonus[0], "attack bonus of %s", c)
		}
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "horse_archer", Level: 40, X: 3, Y: 3})
		h.place("b", v6Unit{Class: "horse_crossbow", Level: 40, X: 3, Y: 6})
		assert.Equal(t, x.Bool("attack_equal"), h.stats("a").Attack == h.stats("b").Attack,
			"궁기병 %d, 노기병 %d", h.stats("a").Attack, h.stats("b").Attack)
	})

	t.Run("S-4-4", func(t *testing.T) {
		x := v6Expect(t, "S-4-4")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "pikeman", Level: 40, X: 5, Y: 6})
		h.char("a").Points = x.Int("spent")
		v6sOpenWindow(h, "a")
		buys, spent := 0, 0
		for range 20 {
			l := v6sSorted(h.e.Learnable("a"))
			if len(l) == 0 {
				break
			}
			before := h.char("a").Points
			if err := v6sLearn(h, "a", l[0]); err != nil {
				t.Logf("buy %s refused: %v", l[0], err)
				break
			}
			buys++
			spent += before - h.char("a").Points
			v6sOpenWindow(h, "a")
		}
		assert.Equal(t, x.Int("buys"), buys)
		assert.Equal(t, x.Int("spent"), spent)
		assert.Equal(t, x.Int("points_after"), h.char("a").Points)
		assert.Equal(t, x.Strs("learned"), v6sSorted(h.char("a").Learned))
		assert.Equal(t, v6sSorted(x.Strs("left_learnable")), v6sSorted(h.e.Learnable("a")))
	})
}

func TestV6S_TroopPlans(t *testing.T) {
	plan := func(c content.Class) [][]any {
		out := [][]any{}
		for _, lt := range c.Plan {
			out = append(out, []any{float64(lt.Level), lt.Trait})
		}
		slices.SortFunc(out, func(a, b []any) int {
			if a[0].(float64) != b[0].(float64) {
				return int(a[0].(float64) - b[0].(float64))
			}
			return strings.Compare(a[1].(string), b[1].(string))
		})
		return out
	}
	want := func(v any) [][]any {
		out := [][]any{}
		for _, p := range v.([]any) {
			out = append(out, p.([]any))
		}
		return out
	}

	t.Run("S-5-1", func(t *testing.T) {
		x := v6Expect(t, "S-5-1")
		d := v6Base(t)
		plans := x.Sub("plans")
		for _, c := range plans.Keys() {
			assert.Equal(t, want(plans.get(c)), plan(d.Classes[c]), "Plan of %s", c)
		}
	})

	t.Run("S-5-2", func(t *testing.T) {
		x := v6Expect(t, "S-5-2")
		d := v6StoryData(t)
		d.Characters["v6s_troop"] = content.Character{Name: "v6s troop", Class: "guards", Template: true}
		at := func(class string, lv int) []string { return d.PlannedTraits("v6s_troop", class, lv, nil) }
		assert.Equal(t, x.Strs("guards_49"), v6sSorted(at("guards", 49)))
		assert.Contains(t, at("guards", 50), x.Str("guards_50_adds"))
		assert.NotContains(t, at("guards", 49), x.Str("guards_50_adds"))
		assert.Equal(t, x.Strs("guards_60_highest"), v6sSorted(d.TraitHighest(at("guards", 60))))
		assert.NotContains(t, at("pikeman", 59), x.Str("pikeman_59_lacks"))
		assert.Contains(t, at("pikeman", 60), x.Str("pikeman_60_has"))
		found := false
		for id, cl := range d.Classes {
			if cl.Deprecated || id == "turban" || id == "mystic" || id == "commoner" {
				continue
			}
			if slices.Contains(at(id, 99), "deputy_appoint") {
				found = true
				t.Logf("%s plans 부관임명", id)
			}
		}
		assert.Equal(t, x.Bool("deputy_appoint_anywhere"), found)
		kept := x.Sub("kept_plans")
		for _, c := range kept.Keys() {
			assert.Equal(t, want(kept.get(c)), plan(d.Classes[c]), "보류 병종 %s", c)
		}
	})

	t.Run("S-5-4", func(t *testing.T) {
		x := v6Expect(t, "S-5-4")
		k := x.Float("counter_k")
		require.Equal(t, x.Int("at100"), v6Floor(100, k))
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "light_infantry", Level: 50, X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", Class: "guards", Level: 50, X: 6, Y: 6})
		plan := h.e.data.PlannedTraits(h.char("d").Def, "guards", 50, nil)
		h.char("d").TraitsOverride = &plan
		assert.Contains(t, plan, x.Str("planned_has"))
		h.sure()
		B := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("d", "counter_art", "counter_art_2") })
		cs := h.blows(h.attack("a", "d"), "d", "a")
		require.NotEmpty(t, cs, "d counters")
		assert.Equal(t, v6Floor(B, k), cs[0].Damage, "반격 첫 타, B %v", B)
	})

	t.Run("S-5-3", func(t *testing.T) {
		x := v6Expect(t, "S-5-3")
		d := v6StoryData(t)
		assert.Equal(t, x.Strs("at69"), v6sSorted(d.PlannedTraits("liuye", "catapult", 69, nil)))
		assert.Equal(t, x.Strs("at45"), v6sSorted(d.PlannedTraits("liuye", "catapult", 45, nil)))
		assert.Equal(t, x.Strs("plan_skip"), v6sStrings(v6sRawCharacters(t)["liuye"]["PlanSkip"]))
	})
}

func TestV6S_Assignments(t *testing.T) {
	officers := func(t *testing.T, x v6X, d *content.Data) {
		t.Helper()
		o := x.Sub("officers")
		for _, id := range o.Keys() {
			w := o.Sub(id)
			c, ok := d.Characters[id]
			if !assert.True(t, ok, "officer %s", id) {
				continue
			}
			assert.Equal(t, w.Str("class"), c.Class, "%s class", id)
			assert.Equal(t, v6sSorted(w.Strs("learn")), v6sSorted(c.Learn), "%s Learn", id)
			assert.Equal(t, v6sList(w, "traits"), append([]string{}, c.Traits...), "%s Traits (NPC plan order)", id)
			ta := map[string]int{}
			sub := w.Sub("trait_at")
			for _, k := range sub.Keys() {
				ta[k] = sub.Int(k)
			}
			got := map[string]int{}
			maps.Copy(got, c.TraitAt)
			assert.Equal(t, ta, got, "%s TraitAt", id)
		}
	}

	t.Run("S-6-1", func(t *testing.T) {
		officers(t, v6Expect(t, "S-6-1"), v6Base(t))
	})

	t.Run("S-6-2", func(t *testing.T) {
		x := v6Expect(t, "S-6-2")
		d := v6Base(t)
		officers(t, x, d)
		out := x.Sub("outside")
		for _, id := range out.Keys() {
			w, c := out.Sub(id), d.Characters[id]
			for _, k := range []string{"traits_has", "learn_has"} {
				list := c.Traits
				if k == "learn_has" {
					list = c.Learn
				}
				for _, tr := range w.Strs(k) {
					assert.Contains(t, list, tr, "%s %s", id, k)
				}
			}
			for _, k := range []string{"traits_lacks", "learn_lacks"} {
				list := c.Traits
				if k == "learn_lacks" {
					list = c.Learn
				}
				for _, tr := range w.Strs(k) {
					assert.NotContains(t, list, tr, "%s %s", id, k)
				}
			}
		}
		ex := x.Sub("outside_exact")
		for _, id := range ex.Keys() {
			w, c := ex.Sub(id), d.Characters[id]
			if w.Has("traits") {
				assert.Equal(t, v6sList(w, "traits"), append([]string{}, c.Traits...), "%s Traits", id)
			}
			if w.Has("learn") {
				assert.Equal(t, v6sList(w, "learn"), append([]string{}, c.Learn...), "%s Learn", id)
			}
			if w.Has("class") {
				assert.Equal(t, w.Str("class"), c.Class, "%s class", id)
			}
		}
		removed := map[string]bool{}
		for _, r := range v6sCatalog(t).Removed {
			removed[r.ID] = true
		}
		refs := 0
		for id, c := range d.Characters {
			for _, tr := range append(append(slices.Clone(c.Traits), c.Learn...), slices.Collect(maps.Keys(c.TraitAt))...) {
				if removed[tr] {
					refs++
					t.Logf("%s refers to removed %s", id, tr)
				}
			}
		}
		assert.Equal(t, x.Int("removed_refs"), refs)
	})

	// own is an officer's own NPC plan at a level (TraitAt included), without any class plan.
	own := func(d *content.Data, id string, lv int) []string {
		return v6sSorted(d.PlannedTraits(id, "v6s_noplan", lv, nil))
	}
	noPlan := func(t *testing.T) *content.Data {
		d := v6StoryData(t)
		d.Classes["v6s_noplan"] = content.Class{Name: "v6s no plan"}
		return d
	}

	t.Run("S-6-3", func(t *testing.T) {
		x := v6Expect(t, "S-6-3")
		d := noPlan(t)
		oa := x.Sub("own_at")
		for _, lv := range v6sLevels(t, oa) {
			// 검증 역할(P-302): own()은 정렬해 돌려주므로 예상값(계획 순서)도 정렬해 집합으로 비교한다. 예상값은 그대로.
			assert.Equal(t, v6sSorted(oa.Strs(strconv.Itoa(lv))), own(d, "xuchu", lv), "허저 %d레벨", lv)
		}
		sl, oc := x.Sub("stage_levels"), x.Sub("own_count_at_stage")
		for _, st := range sl.Keys() {
			lv, ok := v6sStageLevel(d, st, "xuchu")
			if !assert.True(t, ok, "허저 in %s", st) {
				continue
			}
			assert.Equal(t, sl.Int(st), lv, "허저 %s 레벨", st)
			assert.Len(t, own(d, "xuchu", sl.Int(st)), oc.Int(st), "허저 %s 고유 개수", st)
		}
	})

	t.Run("S-6-4", func(t *testing.T) {
		x := v6Expect(t, "S-6-4")
		d := noPlan(t)
		oa := x.Sub("own_at")
		for _, id := range oa.Keys() {
			w := oa.Sub(id)
			for _, lv := range v6sLevels(t, w) {
				assert.Equal(t, w.Strs(strconv.Itoa(lv)), own(d, id, lv), "%s %d레벨", id, lv)
			}
		}
		assert.NotContains(t, d.TraitHighest(own(d, "caocao", 61)), x.Str("caocao_61_highest_lacks"), "대혼란이 혼란 1단계를 대신한다")
		sl := x.Sub("stage_levels")
		for _, id := range sl.Keys() {
			w := sl.Sub(id)
			for _, st := range w.Keys() {
				lv, ok := v6sStageLevel(d, st, id)
				if assert.True(t, ok, "%s in %s", id, st) {
					assert.Equal(t, w.Int(st), lv, "%s %s 레벨", id, st)
				}
			}
		}
		var spTraits *[]string
		if i := d.StageIndex("B27R"); assert.GreaterOrEqual(t, i, 0) {
			for _, sp := range v6sStageSpawns(d.Stages[i]) {
				if sp.Character == "caocao" {
					spTraits = sp.Traits
					break
				}
			}
		}
		assert.True(t, x.IsNull("b27r_caocao_spawn_traits") == (spTraits == nil), "B27R 조조 Spawn.Traits %v", spTraits)
	})

	t.Run("S-6-5", func(t *testing.T) {
		x := v6Expect(t, "S-6-5")
		d := v6Base(t)
		free := v6sFree(t)
		inserted := x.Sub("inserted")
		overlaps, uncovered := 0, 0
		for _, id := range v6sTableOfficers(t) {
			ch, ok := d.Characters[id]
			if !ok {
				continue
			}
			line := v6sOwnLine(d, free, id)
			for _, tr := range ch.Learn {
				if line[d.TraitGroup(tr)] {
					overlaps++
					t.Logf("%s: Learn %s overlaps its class line", id, tr)
				}
			}
			var allowed []string
			if inserted.Has(id) {
				allowed = inserted.Strs(id)
			}
			for _, tr := range ch.Traits {
				if !slices.Contains(ch.Learn, tr) && !slices.Contains(allowed, tr) {
					uncovered++
					t.Logf("%s: plan %s is neither a candidate nor an inserted prerequisite", id, tr)
				}
			}
		}
		assert.Equal(t, x.Int("overlaps"), overlaps)
		assert.Equal(t, x.Int("uncovered"), uncovered)
	})
}

// v6sTableOfficers are the officers of the assignment tables (S-6-1 and S-6-2), read from the expected file
// directly (v6Expect would tie them to another subtest).
func v6sTableOfficers(t testing.TB) []string {
	t.Helper()
	f, err := v6ReadFile(filepath.Join(v6ExpectDir, "expected-S.json"))
	require.NoError(t, err)
	var ids []string
	for _, c := range f.Cases {
		if c.ID == "S-6-1" || c.ID == "S-6-2" {
			ids = append(ids, slices.Collect(maps.Keys(c.Expect["officers"].(map[string]any)))...)
		}
	}
	slices.Sort(ids)
	return ids
}

// v6sOwnLine is the class line 6.1절 6번 (and the audit TestOfficerTraitsDoNotDuplicateOwnClass) checks the
// candidates against: the officer's final class's AllPool (its own line) and Plan, and the line's Free.
func v6sOwnLine(d *content.Data, free map[string]string, def string) map[string]bool {
	out := map[string]bool{}
	cl, ok := d.Classes[d.Characters[def].Class]
	if !ok {
		return out
	}
	for _, t := range cl.AllPool() {
		out[d.TraitGroup(t)] = true
	}
	for _, lt := range cl.Plan {
		out[d.TraitGroup(lt.Trait)] = true
	}
	if f := free[d.ClassLine(d.Characters[def].Class)[0]]; f != "" {
		out[d.TraitGroup(f)] = true
	}
	return out
}

// v6sStageSpawns are every spawn of a stage: its enemies, its party and those its events bring.
func v6sStageSpawns(st content.Stage) []content.Spawn {
	out := append(slices.Clone(st.Enemies), st.Party...)
	for _, ev := range st.Events {
		for _, a := range ev.Do {
			out = append(out, a.Spawns...)
		}
	}
	return out
}

// v6sStageLevel is the level a named officer enters a stage at as an enemy or AI ally: SpawnLevel with the
// difficulty's enemy shift (the same at every difficulty, 0.15).
func v6sStageLevel(d *content.Data, stage, char string) (int, bool) {
	i := d.StageIndex(stage)
	if i < 0 {
		return 0, false
	}
	shift := 0.0
	if diff, ok := d.Rules.DifficultyOf("normal"); ok {
		shift = diff.EnemyShift
	}
	for _, sp := range v6sStageSpawns(d.Stages[i]) {
		if sp.Character == char {
			sp.Shift += shift
			return d.SpawnLevel(d.StageOrder(stage), sp), true
		}
	}
	return 0, false
}
