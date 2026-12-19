package content_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForRandomRules(t *testing.T) {
	base, err := content.Load("../../assets/data")
	require.NoError(t, err)

	opt := content.RandomOptions{Seed: "팽성 오합지졸 태사자", Enemies: true}
	r1 := base.ForRandom(opt)
	r2 := base.ForRandom(opt)
	rOther := base.ForRandom(content.RandomOptions{Seed: "천하 최강 제갈량", Enemies: true})
	rNoEnemy := base.ForRandom(content.RandomOptions{Seed: "팽성 오합지졸 태사자", Enemies: false})

	t.Run("determinism and seed separation", func(t *testing.T) {
		assert.Equal(t, r1.Equipment["qinglong_blade"].Traits, r2.Equipment["qinglong_blade"].Traits)
		assert.Equal(t, r1.Characters["guanyu"].Learn, r2.Characters["guanyu"].Learn)
		assert.Equal(t, r1.Characters["caocao"].Traits, r2.Characters["caocao"].Traits)

		diff := 0
		for id, eq := range r1.Equipment {
			if len(eq.Traits) > 0 && !slices.Equal(eq.Traits, rOther.Equipment[id].Traits) {
				diff++
			}
		}
		assert.Greater(t, diff, 10, "different seed should produce different equipment traits")
	})

	t.Run("idempotent on repeated ForRandom calls", func(t *testing.T) {
		again := r1.ForRandom(opt)
		assert.Same(t, r1, again)
		assert.Same(t, r1, r1.ForRandom(content.RandomOptions{Seed: "  " + opt.Seed + "  ", Enemies: opt.Enemies}))
		afterDiff := r1.ForDifficulty("hard").ForRandom(opt)
		assert.Equal(t, r1.Equipment["serpent_spear"].Traits, afterDiff.Equipment["serpent_spear"].Traits)
		assert.Equal(t, r1.Characters["guanyu"].Learn, afterDiff.Characters["guanyu"].Learn)
	})

	t.Run("equipment has no duplicates, no prerequisites, and matches tags", func(t *testing.T) {
		seen := map[string]string{}
		for id, eq := range r1.Equipment {
			for _, tid := range eq.Traits {
				tr := base.Traits[tid]
				assert.Empty(t, tr.Requires, "equipment %s got prerequisite trait %s", id, tid)
				if prev, dup := seen[tid]; dup {
					t.Errorf("duplicate equipment trait %s on %s and %s", tid, prev, id)
				}
				seen[tid] = id
			}
		}
		// Spot check tag sanity: melee blade never gets ranged/spell; fan never gets melee/ranged.
		for _, tid := range r1.Equipment["qinglong_blade"].Traits {
			tr := base.Traits[tid]
			assert.NotEqual(t, "strategy", tr.Kind, "청룡언월도 should not get strategy trait %s", tid)
			assert.NotContains(t, tr.Needs, content.NeedRanged, "청룡언월도 should not get ranged trait %s", tid)
		}
		for _, tid := range r1.Equipment["feather_fan"].Traits {
			tr := base.Traits[tid]
			assert.NotContains(t, tr.Needs, content.NeedMelee, "백우선 should not get melee trait %s", tid)
			assert.NotContains(t, tr.Needs, content.NeedRanged, "백우선 should not get ranged trait %s", tid)
		}
	})

	t.Run("officers keep count, bundle prerequisites in order, and respect Enemies flag", func(t *testing.T) {
		roots := map[string]bool{} // spell roots (9.2절): a drawn trait may build on one the officer gets elsewhere
		for _, s := range base.Skills {
			if len(s.Requires) == 1 {
				roots[s.Requires[0]] = true
			}
		}
		for id, orig := range base.Characters {
			if orig.Template {
				continue
			}
			got := r1.Characters[id]
			if orig.Playable {
				assert.Equal(t, len(orig.Learn), len(got.Learn), "playable %s learn count", id)
				// Every prerequisite but a spell root must either be of a group the officer's class line teaches or
				// come earlier in got.Learn, and randomized unique traits must not share a group with the line: every
				// class reachable from the line's first one, its pool and plan, and its free trait.
				line := map[string]bool{}
				if f := base.FreeTrait(orig.Class); f != "" {
					line[base.TraitGroup(f)] = true
				}
				var walkPool func(string)
				walkPool = func(cid string) {
					cl, ok := base.Classes[cid]
					if !ok {
						return
					}
					for _, p := range cl.AllPool() {
						line[base.TraitGroup(p)] = true
					}
					for _, pl := range cl.Plan {
						line[base.TraitGroup(pl.Trait)] = true
					}
					for _, next := range base.Promotes(id, cid) {
						walkPool(next)
					}
				}
				walkPool(base.ClassLine(orig.Class)[0])
				for i, tid := range got.Learn {
					g := base.TraitGroup(tid)
					assert.False(t, line[g], "officer %s got class-line trait %s as unique trait", id, tid)
					for _, req := range base.Traits[tid].Requires {
						rg := base.TraitGroup(req)
						inEarlier := slices.ContainsFunc(got.Learn[:i], func(p string) bool { return base.TraitGroup(p) == rg })
						assert.True(t, inEarlier || line[rg] || rg == g || roots[req], "officer %s trait %s missing prereq %s", id, tid, req)
					}
				}
			} else {
				// Enemies: false leaves non-playable unchanged.
				assert.Equal(t, orig.Traits, rNoEnemy.Characters[id].Traits, "non-playable %s unchanged when Enemies=false", id)
				assert.Equal(t, len(orig.Traits), len(got.Traits), "enemy %s trait count", id)
			}
		}
		// 관우(근접 기병) must never receive ranged-only traits.
		for _, tid := range r1.Characters["guanyu"].Learn {
			assert.NotContains(t, base.Traits[tid].Needs, content.NeedRanged, "관우 should not get ranged trait %s", tid)
		}
	})

	t.Run("GenerateRandomSeed builds 3-word Korean phrase and catalog is complete", func(t *testing.T) {
		rs := base.RandomSeeds
		require.NotEmpty(t, rs.Places)
		require.Len(t, rs.Adjectives, 64)
		require.Len(t, rs.Officers, 128)
		require.NotEmpty(t, rs.PlaceLayers)
		require.NotEmpty(t, rs.PlaceRegions)
		require.NotEmpty(t, rs.AdjectiveCategories)
		require.NotEmpty(t, rs.OfficerFactions)
		require.NotEmpty(t, rs.OfficerRoles)

		layerSet := map[string]bool{}
		for _, g := range rs.PlaceLayers {
			layerSet[g.ID] = true
		}
		regionSet := map[string]bool{}
		for _, g := range rs.PlaceRegions {
			regionSet[g.ID] = true
		}
		placeNames := map[string]bool{}
		byLayerRegion := map[[2]string]int{}
		byLayer := map[string][]content.RandomSeedPlace{}
		for _, p := range rs.Places {
			assert.True(t, layerSet[p.Layer], "unknown layer %q for %s", p.Layer, p.Name)
			assert.True(t, regionSet[p.Region], "unknown region %q for %s", p.Region, p.Name)
			assert.False(t, placeNames[p.Name], "duplicate place %s", p.Name)
			placeNames[p.Name] = true
			byLayerRegion[[2]string{p.Layer, p.Region}]++
			byLayer[p.Layer] = append(byLayer[p.Layer], p)
		}
		// Every layer must have at least one place in every sub-region (no empty regions like Jingzhou).
		for _, l := range rs.PlaceLayers {
			for _, rg := range rs.PlaceRegions[1:] {
				assert.Positive(t, byLayerRegion[[2]string{l.ID, rg.ID}], "layer %s missing places in region %s", l.ID, rg.ID)
			}
		}
		// Places within the same layer should not sit right on top of each other.
		for layer, list := range byLayer {
			for i := 0; i < len(list); i++ {
				for j := i + 1; j < len(list); j++ {
					dx := list[i].At[0] - list[j].At[0]
					dy := list[i].At[1] - list[j].At[1]
					assert.GreaterOrEqual(t, dx*dx+dy*dy, 0.11*0.11, "layer %s places %s and %s are too close", layer, list[i].Name, list[j].Name)
				}
			}
		}
		catSet := map[string]bool{}
		for _, g := range rs.AdjectiveCategories {
			catSet[g.ID] = true
		}
		adjNames := map[string]bool{}
		for _, a := range rs.Adjectives {
			assert.True(t, catSet[a.Category], "unknown category %q for %s", a.Category, a.Name)
			assert.False(t, adjNames[a.Name], "duplicate adj %s", a.Name)
			adjNames[a.Name] = true
		}
		facSet := map[string]bool{}
		for _, g := range rs.OfficerFactions {
			facSet[g.ID] = true
		}
		roleSet := map[string]bool{}
		for _, g := range rs.OfficerRoles {
			roleSet[g.ID] = true
		}
		offNames := map[string]bool{}
		for _, o := range rs.Officers {
			assert.True(t, facSet[o.Faction], "unknown faction %q for %s", o.Faction, o.Name)
			assert.True(t, roleSet[o.Role], "unknown role %q for %s", o.Role, o.Name)
			assert.False(t, offNames[o.Name], "duplicate officer %s", o.Name)
			offNames[o.Name] = true
		}

		phrase := base.GenerateRandomSeed(rand.New(rand.NewPCG(42, 99)))
		assert.NotEmpty(t, phrase)
		t.Logf("sample generated seed: %s", phrase)
		for _, eid := range []string{"qinglong_blade", "feather_fan", "fire_manual", "red_hare", "yitian_sword"} {
			eq := r1.Equipment[eid]
			names := make([]string, len(eq.Traits))
			for i, tid := range eq.Traits {
				names[i] = fmt.Sprintf("%s(%d)", base.Traits[tid].Name, base.Traits[tid].Cost)
			}
			t.Logf("  %s -> %v", eq.Name, names)
		}
		for _, chid := range []string{"liubei", "guanyu", "zhangfei", "zhugeliang", "caocao"} {
			ch := r1.Characters[chid]
			list := ch.Learn
			if len(list) == 0 {
				list = ch.Traits
			}
			names := make([]string, len(list))
			for i, tid := range list {
				names[i] = fmt.Sprintf("%s(%d)", base.Traits[tid].Name, base.Traits[tid].Cost)
			}
			t.Logf("  %s -> %v", ch.Name, names)
		}
	})
}
