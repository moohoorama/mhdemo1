
package core

// 영역 S 9절: 무작위 배정(결정성, 성질, 수계·지계 경로 보완, 적장 섞기).
//   go test -tags v6s ./internal/core -run 'TestV6S_Random' -v

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// v6sCaseExpect is another case's expect object read straight from the file (no go-field check).
func v6sCaseExpect(t testing.TB, id string) map[string]any {
	t.Helper()
	f, err := v6ReadFile(filepath.Join(v6ExpectDir, "expected-S.json"))
	require.NoError(t, err)
	for _, c := range f.Cases {
		if c.ID == id {
			return c.Expect
		}
	}
	t.Fatalf("no case %s", id)
	return nil
}

// v6sRandomEqual compares what the randomizer changes: officers' Learn·Traits·TraitAt, equipment Traits, manuals.
func v6sRandomEqual(a, b *content.Data) bool {
	for id, c := range a.Characters {
		o := b.Characters[id]
		if !slices.Equal(c.Learn, o.Learn) || !slices.Equal(c.Traits, o.Traits) || !maps.Equal(c.TraitAt, o.TraitAt) {
			return false
		}
	}
	for id, eq := range a.Equipment {
		if !slices.Equal(eq.Traits, b.Equipment[id].Traits) {
			return false
		}
	}
	for id, it := range a.Items {
		if it.Trait != b.Items[id].Trait {
			return false
		}
	}
	return len(a.Characters) == len(b.Characters)
}

// v6sRoots are the spell roots of 9.2절: traits some skill requires alone.
func v6sRoots(d *content.Data) map[string]bool {
	out := map[string]bool{}
	for _, s := range d.Skills {
		if len(s.Requires) == 1 {
			out[s.Requires[0]] = true
		}
	}
	return out
}

// v6sStandalone is 9.2절 standalone(o, t) rules 1, 3 and 4, read leniently (rule 2, the weapon fit, is the
// randomizer's own filter and is not checked here).
func v6sStandalone(d *content.Data, line map[string]bool, t string) bool {
	tr := d.Traits[t]
	g := d.TraitGroup(t)
	for _, r := range tr.Requires {
		if rg := d.TraitGroup(r); rg != g && !line[rg] {
			return false
		}
	}
	onLine := func(s content.Skill, extra string) bool {
		for _, r := range s.Requires {
			if rg := d.TraitGroup(r); rg != extra && !line[rg] {
				return false
			}
		}
		return true
	}
	for _, need := range tr.Needs {
		spell, single := false, false
		for _, alt := range strings.Split(need, "|") {
			switch {
			case alt == content.NeedSpell || strings.HasPrefix(alt, content.NeedSpellOf):
				spell = true
			case alt == content.NeedSingleSpell:
				spell, single = true, true
			}
		}
		if !spell {
			continue
		}
		ok := false
		for _, s := range d.Skills {
			if len(s.Requires) == 0 || s.Kind == "physical" || s.Mode == "self" || single && s.Shape != content.ShapeSingle {
				continue
			}
			if onLine(s, "") {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	opens, ok := false, false
	for _, s := range d.Skills {
		if !slices.ContainsFunc(s.Requires, func(r string) bool { return d.TraitGroup(r) == g }) {
			continue
		}
		opens = true
		if onLine(s, g) {
			ok = true
			break
		}
	}
	return !opens || ok
}

// v6sTelling is the route a chapter's act belongs to ("" both).
func v6sTelling(act string) string {
	if _, tail, ok := strings.Cut(act, "-"); ok {
		return tail
	}
	return ""
}

// v6sRouteChapters are the chapters a player of route r plays, in story order.
func v6sRouteChapters(d *content.Data, r string) []content.Chapter {
	var out []content.Chapter
	for _, c := range d.Chapters {
		if tell := v6sTelling(c.Act); tell == "" || tell == r {
			out = append(out, c)
		}
	}
	return out
}

// v6sObtainable is 9.6절's test: on route r, an element trait e comes from (a) a joining player officer's learn
// pool, or — unless officersOnly — (b) equipment or (c) a manual the route's shops, rewards, grants and the
// starting stock give.
func v6sObtainable(d *content.Data, free map[string]string, r, e string, officersOnly bool) bool {
	joiners := slices.Clone(d.Campaign.Roster)
	items := slices.Collect(maps.Keys(d.Campaign.Inventory))
	items = append(items, slices.Collect(maps.Keys(d.Campaign.Warehouse))...)
	for _, c := range v6sRouteChapters(d, r) {
		for _, id := range append(slices.Clone(c.Nodes), c.Events...) {
			n := d.Node(id)
			switch n.Kind {
			case "join":
				joiners = append(joiners, n.Character)
			case "grant":
				items = append(items, n.Item)
			case "explore":
				items = append(items, slices.Collect(maps.Keys(v6sSoldIn(d, n.Explore)))...)
			case "battle":
				i := d.StageIndex(n.Stage)
				if i < 0 {
					continue
				}
				st := d.Stages[i]
				for _, ev := range st.Events {
					for _, a := range ev.Do {
						if a.Kind == "join" {
							for _, sp := range a.Spawns {
								joiners = append(joiners, sp.Character)
							}
						}
					}
				}
				joiners = append(joiners, st.Reserve...)
				items = append(items, slices.Collect(maps.Keys(st.Reward))...)
				for _, sub := range st.Sub {
					items = append(items, slices.Collect(maps.Keys(sub.Reward))...)
				}
			}
		}
	}
	g := d.TraitGroup(e)
	for _, j := range joiners {
		c, ok := d.Characters[j]
		if !ok || !c.Playable {
			continue
		}
		if slices.ContainsFunc(c.Learn, func(t string) bool { return d.TraitGroup(t) == g }) || v6sLineFamilies(d, free, j)[g] {
			return true
		}
	}
	if officersOnly {
		return false
	}
	for _, id := range items {
		if eq, ok := d.Equipment[id]; ok && slices.Contains(eq.Traits, e) {
			return true
		}
		if it, ok := d.Items[id]; ok && it.Effect == content.ItemLearnTrait && it.Trait == e {
			return true
		}
	}
	return false
}

func TestV6S_Random(t *testing.T) {
	t.Run("S-9-1", func(t *testing.T) {
		x := v6Expect(t, "S-9-1")
		d := v6StoryData(t)
		opt := content.RandomOptions{Seed: "v6s-결정성", Enemies: true}
		a, b := d.ForRandom(opt), d.ForRandom(opt)
		assert.Equal(t, x.Bool("same"), v6sRandomEqual(a, b) && v6sRandomEqual(b, a))
		assert.Equal(t, x.Bool("reapply_same"), a.ForRandom(opt) == a)
		c := d.ForRandom(content.RandomOptions{Seed: "v6s-다른 시드", Enemies: true})
		assert.Equal(t, x.Bool("different_seed_differs"), !v6sRandomEqual(a, c))
	})

	t.Run("S-9-2", func(t *testing.T) {
		x := v6Expect(t, "S-9-2")
		d := v6StoryData(t)
		free := v6sFree(t)
		roots := v6sRoots(d)
		allies := v6sCaseExpect(t, "S-6-1")["officers"].(map[string]any)
		got := map[string]int{}
		note := func(k, f string, a ...any) {
			got[k]++
			if got[k] <= 3 {
				t.Logf(k+": "+f, a...)
			}
		}
		seeds := x.Int("seeds")
		for i := range seeds {
			rd := d.ForRandom(content.RandomOptions{Seed: fmt.Sprintf("v6s-%d", i)})
			for _, id := range slices.Sorted(maps.Keys(d.Characters)) {
				c := d.Characters[id]
				if !c.Playable || len(c.Learn) == 0 {
					continue
				}
				var keep []string
				for _, tr := range c.Learn {
					for k := range d.Traits[tr].Effects {
						if strings.HasPrefix(k, content.FxWield) {
							keep = append(keep, tr)
							break
						}
					}
				}
				n := len(c.Learn) - len(keep)
				nc := rd.Characters[id]
				var picked []string
				for _, tr := range nc.Learn {
					if !slices.Contains(keep, tr) {
						picked = append(picked, tr)
					}
				}
				_, inTable := allies[id]
				if len(picked) != n || inTable && n != 4 {
					note("count_mismatch", "seed %d %s n %d picked %v", i, id, n, picked)
				}
				for _, k := range keep {
					if !slices.Contains(nc.Learn, k) {
						note("keep_lost", "seed %d %s lost %s", i, id, k)
					}
				}
				if !slices.Equal(nc.Traits, picked) {
					note("traits_neq_picked", "seed %d %s Traits %v picked %v", i, id, nc.Traits, picked)
				}
				line := v6sLineFamilies(rd, free, id)
				fams := map[string]bool{}
				stand := false
				for j, tr := range picked {
					g := rd.TraitGroup(tr)
					if fams[g] {
						note("dup_families", "seed %d %s %s", i, id, tr)
					}
					fams[g] = true
					if line[g] {
						note("pool_overlap", "seed %d %s %s", i, id, tr)
					}
					if g == "relentless" || g == "deadly" {
						note("banned", "seed %d %s %s", i, id, tr)
					}
					if v6sStandalone(rd, line, tr) {
						stand = true
					}
					for _, r := range rd.Traits[tr].Requires {
						rg := rd.TraitGroup(r)
						if rg == g || roots[r] || line[rg] {
							continue
						}
						if !slices.ContainsFunc(picked[:j], func(p string) bool { return rd.TraitGroup(p) == rg }) {
							note("prereq_out_of_order", "seed %d %s %s needs %s", i, id, tr, r)
						}
					}
				}
				if len(picked) > 0 && !stand {
					note("no_standalone", "seed %d %s %v", i, id, picked)
				}
			}
			taught := map[string]string{}
			for _, id := range slices.Sorted(maps.Keys(rd.Items)) {
				it := rd.Items[id]
				if it.Effect != content.ItemLearnTrait {
					continue
				}
				tr := rd.Traits[it.Trait]
				if tr.Cost != 1000 || tr.Stage > 1 {
					note("manual_bad", "seed %d %s teaches %s (cost %d stage %d)", i, id, it.Trait, tr.Cost, tr.Stage)
				}
				if prev, dup := taught[it.Trait]; dup && it.Trait != "water" && it.Trait != "earth" {
					note("manual_dup", "seed %d %s and %s teach %s", i, prev, id, it.Trait)
				}
				taught[it.Trait] = id
			}
			if pm, pl := rd.Items["pangtong_manual"], rd.Characters["pangtong"]; slices.Contains(pl.Learn, "chain") {
				if pm.Trait != "chain" {
					note("owner_manual_bad", "seed %d pangtong_manual %s while 방통 has 연환", i, pm.Trait)
				}
			} else if len(pl.Traits) == 0 || pm.Trait != pl.Traits[0] {
				note("owner_manual_bad", "seed %d pangtong_manual %s, 방통 picked %v", i, pm.Trait, pl.Traits)
			}
			used := map[string]string{}
			for _, id := range slices.Sorted(maps.Keys(rd.Equipment)) {
				eq := rd.Equipment[id]
				if len(eq.Traits) == 0 || slices.Equal(eq.Traits, d.Equipment[id].Traits) {
					continue
				}
				for _, tr := range eq.Traits {
					def := rd.Traits[tr]
					if def.Stage > 1 || len(def.Requires) > 0 || def.Effects[content.FxExtraSubSlot] > 0 || def.Effects[content.FxDeputyAppoint] != 0 || def.Effects[content.FxDeputyPlus] != 0 {
						note("equip_bad", "seed %d %s got %s", i, id, tr)
					}
					if prev, dup := used[tr]; dup {
						note("equip_dup", "seed %d %s and %s got %s", i, prev, id, tr)
					}
					used[tr] = id
				}
			}
		}
		for _, k := range x.Keys() {
			if k == "seeds" {
				continue
			}
			assert.Equal(t, x.Int(k), got[k], k)
		}
	})

	t.Run("S-9-3", func(t *testing.T) {
		x := v6Expect(t, "S-9-3")
		d := v6StoryData(t)
		free := v6sFree(t)
		base := x.Sub("base_via_officers")
		for _, r := range base.Keys() {
			w := base.Sub(r)
			for _, e := range w.Keys() {
				assert.Equal(t, w.Bool(e), v6sObtainable(d, free, r, e, true), "기본 %s %s", r, e)
			}
		}
		all := true
		for i := range x.Int("seeds") {
			rd := d.ForRandom(content.RandomOptions{Seed: fmt.Sprintf("v6s-%d", i)})
			for _, r := range []string{"연의", "가상"} {
				for _, e := range []string{"water", "earth"} {
					if !v6sObtainable(rd, free, r, e, false) {
						all = false
						t.Logf("seed %d: %s has no %s", i, r, e)
					}
				}
			}
		}
		assert.Equal(t, x.Bool("random_all_obtainable"), all)
	})

	t.Run("S-9-4", func(t *testing.T) {
		x := v6Expect(t, "S-9-4")
		d := v6StoryData(t)
		w := d.Traits["water"]
		w.Cost, w.Requires = 0, []string{"fire"}
		d.Traits["water"] = w
		free := v6sFree(t)
		for i := range 3 {
			rd := d.ForRandom(content.RandomOptions{Seed: fmt.Sprintf("v6s-보완-%d", i)})
			var water []string
			for _, id := range slices.Sorted(maps.Keys(rd.Items)) {
				if it := rd.Items[id]; it.Effect == content.ItemLearnTrait && it.Trait == "water" {
					water = append(water, id)
					assert.Equal(t, x.Bool("owner_empty"), it.Owner == "", "seed %d %s", i, id)
				}
			}
			assert.Len(t, water, x.Int("water_manuals"), "seed %d", i)
			var first []string
			for _, c := range v6sRouteChapters(rd, "연의") {
				for _, id := range c.Nodes {
					if n := rd.Node(id); n.Kind == "explore" && first == nil {
						for item := range v6sSoldIn(rd, n.Explore) {
							if it := rd.Items[item]; it.Effect == content.ItemLearnTrait && it.Owner == "" {
								first = append(first, item)
							}
						}
					}
				}
			}
			slices.Sort(first)
			if len(water) == 1 {
				at := slices.Index(first, water[0])
				assert.Equal(t, x.Bool("in_first_manual_walk"), at >= 0, "seed %d: %s in %v", i, water[0], first)
				earth := at >= 0
				for _, id := range first[:max(at, 0)] {
					earth = earth && rd.Items[id].Trait == "earth"
				}
				assert.Equal(t, x.Bool("skipped_before_are_earth"), earth, "seed %d", i)
			}
			ob := x.Sub("obtainable")
			for _, r := range ob.Keys() {
				assert.Equal(t, ob.Bool(r), v6sObtainable(rd, free, r, "water", false), "seed %d %s 수계", i, r)
			}
		}
	})

	t.Run("S-9-5", func(t *testing.T) {
		x := v6Expect(t, "S-9-5")
		d := v6StoryData(t)
		on := d.ForRandom(content.RandomOptions{Seed: "v6s-적장", Enemies: true})
		off := d.ForRandom(content.RandomOptions{Seed: "v6s-적장"})
		count, learn, at, unchanged := true, true, true, true
		for _, id := range slices.Sorted(maps.Keys(d.Characters)) {
			c := d.Characters[id]
			if c.Playable || c.Template || len(c.Traits) == 0 {
				continue
			}
			o := on.Characters[id]
			if len(o.Traits) != len(c.Traits) {
				count = false
				t.Logf("%s: %d traits, was %d", id, len(o.Traits), len(c.Traits))
			}
			if !slices.Equal(o.Learn, o.Traits) {
				learn = false
				t.Logf("%s: Learn %v Traits %v", id, o.Learn, o.Traits)
			}
			if !maps.Equal(o.TraitAt, c.TraitAt) {
				at = false
				t.Logf("%s: TraitAt %v, was %v", id, o.TraitAt, c.TraitAt)
			}
			f := off.Characters[id]
			if !slices.Equal(f.Traits, c.Traits) || !slices.Equal(f.Learn, c.Learn) || !maps.Equal(f.TraitAt, c.TraitAt) {
				unchanged = false
			}
		}
		w := x.Sub("enemies_on")
		assert.Equal(t, w.Bool("count_kept"), count)
		assert.Equal(t, w.Bool("learn_eq_traits"), learn)
		assert.Equal(t, w.Bool("trait_at_kept"), at)
		assert.Equal(t, x.Bool("enemies_off_unchanged"), unchanged)
	})
}
