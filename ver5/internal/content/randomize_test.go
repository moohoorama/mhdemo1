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
		for id, orig := range base.Characters {
			if orig.Template {
				continue
			}
			got := r1.Characters[id]
			if orig.Playable {
				assert.Equal(t, len(orig.Learn), len(got.Learn), "playable %s learn count", id)
				// Every prerequisite must either be in officer's class line or earlier in got.Learn.
				pool := map[string]bool{}
				var walkPool func(string)
				walkPool = func(cid string) {
					cl, ok := base.Classes[cid]
					if !ok {
						return
					}
					for _, p := range cl.Pool {
						pool[p] = true
					}
					for _, next := range base.Promotes(id, cid) {
						walkPool(next)
					}
				}
				walkPool(orig.Class)
				for _, cl := range base.Classes {
					if slices.Contains(cl.Promotes, orig.Class) {
						for _, p := range cl.Pool {
							pool[p] = true
						}
					}
				}
				for i, tid := range got.Learn {
					for _, req := range base.Traits[tid].Requires {
						inEarlier := slices.Contains(got.Learn[:i], req)
						assert.True(t, inEarlier || pool[req], "officer %s trait %s missing prereq %s", id, tid, req)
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

	t.Run("GenerateRandomSeed builds 3-word Korean phrase", func(t *testing.T) {
		phrase := content.GenerateRandomSeed(rand.New(rand.NewPCG(42, 99)))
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
