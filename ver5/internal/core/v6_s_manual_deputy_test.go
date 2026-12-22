
package core

// 영역 S 7·8절: 병법서, 부관 공유.
//   go test -tags v6s ./internal/core -run 'TestV6S_(Manuals|Deputy)' -v

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// v6sManual adds a test manual teaching trait to the arena's data and returns its id.
func v6sManual(h *v6H, trait string) string {
	h.t.Helper()
	h.needTraits(trait)
	id := "v6s_manual_" + trait
	h.e.data.Items[id] = content.Item{Name: id, Effect: content.ItemLearnTrait, Trait: trait}
	return id
}

func TestV6S_Manuals(t *testing.T) {
	t.Run("S-7-1", func(t *testing.T) {
		x := v6Expect(t, "S-7-1")
		e, err := NewAtWith(v6StoryData(t), 1, "c01-battle", "normal", Start{Level: 10})
		require.NoError(t, err)
		e.state.Learning = nil
		e.state.Inventory["manual_horse_archery"] = 1
		r, err := e.Apply(Command{Kind: "item", Actor: "liubei", Target: "liubei", Item: "manual_horse_archery"})
		require.NoError(t, err, "유비가 기사 병법서를 쓴다")
		assert.Equal(t, x.Bool("learned"), slices.Contains(e.char("liubei").Learned, "horse_archery"))
		assert.Equal(t, x.Int("stock_after"), e.state.Inventory["manual_horse_archery"])
		assert.True(t, slices.ContainsFunc(r.Events, func(ev Event) bool {
			return ev.Kind == x.Str("event") && ev.Actor == "liubei" && ev.Target == "horse_archery"
		}))
		assert.Equal(t, x.Bool("idle"), e.TraitIdle("liubei", "", "horse_archery"), "기병이 아니라 발휘되지 않는다")
	})

	t.Run("S-7-2", func(t *testing.T) {
		x := v6Expect(t, "S-7-2")
		cases := map[string]func(h *v6H) string{
			"free_accuracy_up": func(h *v6H) string {
				h.place("a", v6Unit{Class: "royal_guard", Level: 40, X: 5, Y: 6})
				return v6sManual(h, "accuracy_up")
			},
			"free_brace": func(h *v6H) string {
				h.place("a", v6Unit{Class: "light_infantry", Level: 20, X: 5, Y: 6})
				return v6sManual(h, "brace_prep")
			},
			"higher_stage_learned": func(h *v6H) string {
				h.place("a", v6Unit{Class: "archer", Level: 20, X: 5, Y: 6, Traits: []string{"brace_prep_2"}})
				return v6sManual(h, "brace_prep")
			},
			"same_stage_learned": func(h *v6H) string {
				h.place("a", v6Unit{Class: "archer", Level: 20, X: 5, Y: 6, Traits: []string{"counter_art"}})
				return v6sManual(h, "counter_art")
			},
			"equipment_stage_2": func(h *v6H) string {
				h.place("a", v6Unit{Class: "archer", Level: 20, X: 5, Y: 6, Equip: []string{"tangni_armor"}})
				return v6sManual(h, "brace_prep")
			},
			"owner_chain": func(h *v6H) string {
				h.place("a", v6Unit{Class: "royal_guard", Level: 40, X: 5, Y: 6})
				return "pangtong_manual"
			},
			"own_plan": func(h *v6H) string {
				h.place("a", v6Unit{Class: "archer", Level: 20, X: 5, Y: 6})
				def := h.char("a").Def
				c := h.e.data.Characters[def]
				c.Traits = []string{"swiftness"}
				h.e.data.Characters[def] = c
				require.Equal(t, "swiftness", h.e.data.Items["manual_focus"].Trait, "manual_focus teaches 속공")
				return "manual_focus"
			},
		}
		require.ElementsMatch(t, x.Keys(), keys(cases))
		for _, name := range x.Keys() {
			h := v6Arena(t)
			item := cases[name](h)
			assert.Equal(t, x.Bool(name), h.e.CanLearnTraitOfficer(item, "a"), name)
		}
	})

	t.Run("S-7-3", func(t *testing.T) {
		x := v6Expect(t, "S-7-3")
		weak := [6]int{10, 10, 10, 10, 10, 10}
		h := v6Arena(t)
		h.place("m", v6Unit{Class: "light_cavalry", Level: 30, X: 2, Y: 2})
		assert.Equal(t, x.Bool("deputy_can_learn"), h.e.CanLearnTraitOfficer("pangtong_manual", "m"), "연환 병법서는 책략 없는 장수도 배운다")

		h.place("a", v6Unit{Class: "scholar", Level: 30, X: 5, Y: 6, Traits: []string{"fire"},
			Deputy: &v6Unit{Class: "light_cavalry", Level: 30, Stats: weak, Traits: []string{"chain"}}})
		h.place("b", v6Unit{Class: "light_infantry", Level: 30, X: 2, Y: 9,
			Deputy: &v6Unit{Class: "light_cavalry", Level: 30, Stats: weak, Traits: []string{"chain"}}})
		h.place("d1", v6Unit{Side: "enemy", Level: 30, X: 6, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", Level: 30, X: 7, Y: 6})
		h.setHP("d2", h.maxHP("d2")/2)
		h.sure()
		h.setMP("a", 99)
		assert.Equal(t, x.Bool("leader_has_chain"), slices.Contains(h.traitsOf("a"), "chain"))
		assert.Equal(t, x.Bool("leader_idle"), h.e.TraitIdle("a", "", "chain"), "초열이 있는 주장")
		assert.Equal(t, x.Bool("no_spell_leader_idle"), h.e.TraitIdle("b", "", "chain"), "책략 없는 주장")
		r := h.skill("a", "scorch", "d1")
		hit := false
		for _, b := range h.blows(r, "a", "d2") {
			hit = hit || (b.Hit && b.Damage > 0)
		}
		assert.Equal(t, x.Bool("chain_victim_hit"), hit, "연환이 가장 약한 이웃 d2를 친다")
	})

	t.Run("S-7-4", func(t *testing.T) {
		x := v6Expect(t, "S-7-4")
		d := v6StoryData(t)
		nm := x.Sub("new_manuals")
		sold1, sold2 := map[string]bool{}, map[string]bool{}
		for _, c := range d.Chapters {
			for _, id := range append(slices.Clone(c.Nodes), c.Events...) {
				n := d.Node(id)
				if n.Kind != "explore" {
					continue
				}
				for item := range v6sSoldIn(d, n.Explore) {
					if strings.HasPrefix(c.Act, "1막") {
						sold1[item] = true
					} else if c.Act == "2막" {
						sold2[item] = true
					}
				}
			}
		}
		for _, id := range nm.Keys() {
			it, ok := d.Items[id]
			if !assert.True(t, ok, "manual %s", id) {
				continue
			}
			assert.Equal(t, content.ItemLearnTrait, it.Effect, id)
			assert.Equal(t, nm.Str(id), it.Trait, id)
			assert.Equal(t, x.Bool("sold_in_act2"), sold2[id], "%s sold in a 2막 shop", id)
			assert.Equal(t, x.Bool("sold_in_act1"), sold1[id], "%s sold in a 1막 shop", id)
		}
		for id, it := range d.Items {
			if it.Effect != content.ItemLearnTrait {
				continue
			}
			tr := d.Traits[it.Trait]
			assert.Equal(t, x.Int("manual_cost"), tr.Cost, "%s teaches %s", id, it.Trait)
			assert.LessOrEqual(t, tr.Stage, x.Int("manual_max_stage"), "%s teaches %s", id, it.Trait)
		}
		assert.Equal(t, x.Str("foresight_manual_name"), d.Items["manual_foresight"].Name)
	})
}

// v6sSoldIn is what the shops of a walk sell (any area).
func v6sSoldIn(d *content.Data, file string) map[string]bool {
	out := map[string]bool{}
	if xp := d.Explores[file]; xp != nil {
		for _, a := range xp.Areas {
			for _, p := range a.People {
				if p.Shop != "" {
					for _, id := range d.Shops[p.Shop].Items {
						out[id] = true
					}
				}
			}
		}
	}
	return out
}

func TestV6S_Deputy(t *testing.T) {
	weak := [6]int{10, 10, 10, 10, 10, 10}

	t.Run("S-8-1", func(t *testing.T) {
		x := v6Expect(t, "S-8-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "royal_guard", Level: 40, X: 5, Y: 6, Traits: []string{"charge_aim", "intimidate"},
			Deputy: &v6Unit{Class: "strategist", Level: 40, Stats: weak, Traits: []string{"eight_formation", "firecraft"}, Equip: []string{"white_feather_fan"}}})
		assert.Equal(t, x.Strs("traits"), h.traitsOf("a"))
		assert.NotContains(t, h.traitsOf("a"), x.Str("lacks"), "부관 장비는 공유하지 않는다")
		for _, s := range x.Strs("skills_has") {
			assert.Contains(t, h.skillsOf("a"), s)
		}
	})

	t.Run("S-8-2", func(t *testing.T) {
		x := v6Expect(t, "S-8-2")
		agility := func(own, dep []string) int {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "light_infantry", Level: 30, X: 5, Y: 6, Traits: own, Deputy: &v6Unit{Level: 30, Stats: weak, Traits: dep}})
			return h.stats("a").Agility
		}
		none := agility(nil, nil)
		single := agility([]string{"agility_increase"}, nil)
		both := agility([]string{"agility_increase"}, []string{"agility_increase"})
		assert.Equal(t, x.Bool("both_equals_single"), both == single, "none %d single %d both %d", none, single, both)
		assert.Equal(t, x.Bool("single_above_none"), single > none, "none %d single %d", none, single)
	})

	t.Run("S-8-3", func(t *testing.T) {
		x := v6Expect(t, "S-8-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "light_infantry", Level: 30, X: 5, Y: 6, Traits: []string{"agility_increase"},
			Deputy: &v6Unit{Level: 30, Stats: weak, Traits: []string{"brace_prep_2", "morale_increase"}}})
		got := h.traitsOf("a")
		for _, tr := range x.Strs("has") {
			assert.Contains(t, got, tr)
		}
		for _, tr := range x.Strs("lacks") {
			assert.NotContains(t, got, tr)
		}
	})

	t.Run("S-8-4", func(t *testing.T) {
		x := v6Expect(t, "S-8-4")
		rec := func(own []string, book bool, dep []string) int {
			h := v6Arena(t)
			u := v6Unit{Class: "strategist", Level: 30, X: 5, Y: 6, Traits: own}
			if book {
				u.Equip = []string{"mengde_book"}
			}
			if dep != nil {
				u.Deputy = &v6Unit{Level: 30, Stats: weak, Traits: dep}
			}
			h.place("a", u)
			return h.stats("a").Recovery
		}
		base := rec(nil, false, nil)
		assert.Equal(t, x.Int("book_only"), rec(nil, true, nil)-base, "신서")
		f2 := []string{"foresight", "foresight_2"}
		assert.Equal(t, x.Int("deputy_only"), rec(nil, false, f2)-base, "부관 군략 2단계")
		assert.Equal(t, x.Int("both"), rec(nil, true, f2)-base, "군략 + 신서")
		assert.Equal(t, x.Int("same_trait_twice"), rec(f2, false, f2)-base, "같은 군략은 한 번")
	})

	t.Run("S-8-6", func(t *testing.T) {
		x := v6Expect(t, "S-8-6")
		k, ck := x.Float("k"), x.Float("control_k")
		require.Equal(t, x.Int("at100"), v6Floor(100, k))
		withDep := v6Unit{Class: "light_infantry", Level: 30, Deputy: &v6Unit{Class: "marine", Level: 30, Stats: weak}}
		_, B := v6sTorrent(t, v6sNoSwimWard, withDep)
		got, _ := v6sTorrent(t, nil, withDep)
		assert.Equal(t, v6Floor(B, k), got, "수군 부관의 수영, B %v", B)
		plain, cB := v6sTorrent(t, nil, v6Unit{Class: "light_infantry", Level: 30})
		assert.Equal(t, v6Floor(cB, ck), plain, "부관 없음")
	})

	t.Run("S-8-7", func(t *testing.T) {
		x := v6Expect(t, "S-8-7")
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 30, X: 5, Y: 6, Deputy: &v6Unit{Level: 30, Stats: weak, Traits: []string{"insight"}}})
		h.place("b", v6Unit{Level: 30, X: 5, Y: 9})
		h.place("e", v6Unit{Side: "enemy", Class: "scholar", Level: 30, X: 6, Y: 6, Traits: []string{"fire"}})
		h.place("f", v6Unit{Side: "enemy", Class: "scholar", Level: 30, X: 6, Y: 9, Traits: []string{"fire"}})
		h.setMP("e", h.stats("e").MaxMP)
		h.setMP("f", h.stats("f").MaxMP)
		h.sure()
		h.endSide()
		hpA := h.unit("a").HP
		h.skill("e", "scorch", "a")
		assert.Equal(t, x.Int("blocked_damage"), hpA-h.unit("a").HP, "부관이 준 간파")
		hpB := h.unit("b").HP
		h.skill("f", "scorch", "b")
		assert.Equal(t, x.Bool("control_hit"), h.unit("b").HP < hpB, "간파 없는 대조")
	})

	t.Run("S-8-5", func(t *testing.T) {
		x := v6Expect(t, "S-8-5")
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 30, X: 5, Y: 6, Stats: [6]int{100, 98, 79, 65, 85, 92},
			Deputy: &v6Unit{Level: 30, Stats: [6]int{98, 38, 100, 82, 96, 95}}})
		r, _, _ := h.e.DeputyBlend("a", "a_dep")
		assert.InDelta(t, x.Float("blend"), r, 1e-9, "(92 × 2 + 95) / 300")
		_, attrs, err := h.e.DeputyStats("a", "a_dep")
		require.NoError(t, err)
		assert.Equal(t, x.Int("mind_with_deputy"), attrs[2])
		assert.Equal(t, x.Int("lead_with_deputy"), attrs[0])

		h.place("b", v6Unit{Level: 30, X: 2, Y: 2, Stats: [6]int{91, 76, 82, 75, 87, 99}, Traits: []string{"deputy_appoint", "benevolence"},
			Deputy: &v6Unit{Level: 30, Stats: [6]int{100, 98, 79, 65, 85, 92}}})
		_, attrs, err = h.e.DeputyStats("b", "b_dep")
		require.NoError(t, err)
		assert.Equal(t, x.Ints("benevolence_attrs"), attrs[:])
	})
}
