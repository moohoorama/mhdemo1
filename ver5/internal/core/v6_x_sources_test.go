package core

// 보충 영역 X2: 기본 모드에서 학습 가능한 특성의 얻을 곳(D-314·D-300·D-514). 데이터 감사형 — 실제 데이터
// (v6StoryData: 특성·장수·병종·장비·아이템·상점·이야기·탐험)를 읽는다. 기대값은 expected-X.json에서만 읽는다.

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

// v6x2Group is the group a trait belongs to: its stage-1 id.
func v6x2Group(d *content.Data, id string) string {
	if g := d.Traits[id].Group; g != "" {
		return g
	}
	return id
}

// v6x2Chapter is one chapter of the story in play order with what the walk shops of its explore nodes sell.
type v6x2Chapter struct {
	ID, Act string
	Sold    map[string]bool
}

func v6x2Chapters(d *content.Data) []v6x2Chapter {
	var out []v6x2Chapter
	for _, c := range d.Chapters {
		sold := map[string]bool{}
		for _, id := range append(slices.Clone(c.Nodes), c.Events...) {
			n := d.Node(id)
			if n.Kind != "explore" {
				continue
			}
			for item := range v6x2WalkShops(d, n.Explore) {
				sold[item] = true
			}
		}
		out = append(out, v6x2Chapter{ID: c.ID, Act: c.Act, Sold: sold})
	}
	return out
}

// v6x2WalkShops is what the shops of one walk sell (any area).
func v6x2WalkShops(d *content.Data, file string) map[string]bool {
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

// v6x2Available is every item the basic mode hands out: sold in a shop of any walk, or named anywhere in the
// story (stage, goal and node rewards).
func v6x2Available(t *testing.T, d *content.Data) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for file := range d.Explores {
		for id := range v6x2WalkShops(d, file) {
			out[id] = true
		}
	}
	story, err := json.Marshal([]any{d.Stages, d.Nodes})
	require.NoError(t, err)
	for id := range d.Items {
		if strings.Contains(string(story), `"`+id+`"`) {
			out[id] = true
		}
	}
	return out
}

// v6x2Manuals is the manuals (learn_trait items) that teach a stage of group g.
func v6x2Manuals(d *content.Data, g string) []string {
	var out []string
	for id, it := range d.Items {
		if _, ok := d.Traits[it.Trait]; ok && it.Effect == content.ItemLearnTrait && v6x2Group(d, it.Trait) == g {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// v6x2SoldAny tells whether a chapter keep accepts sells any of items.
func v6x2SoldAny(chs []v6x2Chapter, items []string, keep func(i int, c v6x2Chapter) bool) bool {
	for i, c := range chs {
		if !keep(i, c) {
			continue
		}
		for _, it := range items {
			if c.Sold[it] {
				return true
			}
		}
	}
	return false
}

func TestV6X_ManualSources(t *testing.T) {
	inAct1 := func(_ int, c v6x2Chapter) bool { return strings.HasPrefix(c.Act, "1막") }
	inAct2 := func(_ int, c v6x2Chapter) bool { return c.Act == "2막" }

	t.Run("X-sources-1", func(t *testing.T) {
		x := v6Expect(t, "X-sources-1")
		d := v6StoryData(t)
		learnable := map[string]bool{}
		for id, tr := range d.Traits {
			if tr.Cost > 0 {
				learnable[v6x2Group(d, id)] = true
			}
		}
		require.NotEmpty(t, learnable)
		sourced := map[string]bool{}
		mark := func(ids ...string) {
			for _, id := range ids {
				if _, ok := d.Traits[id]; ok {
					sourced[v6x2Group(d, id)] = true
				}
			}
		}
		for _, c := range d.Characters {
			mark(c.Learn...)
		}
		for _, c := range d.Classes {
			if !c.Deprecated {
				mark(c.AllPool()...)
				mark(c.Free)
			}
		}
		for _, e := range d.Equipment {
			mark(e.Traits...)
			mark(e.Learn...)
		}
		avail := v6x2Available(t, d)
		for id, it := range d.Items {
			if it.Effect == content.ItemLearnTrait && avail[id] {
				mark(it.Trait)
			}
		}
		var none []string
		for g := range learnable {
			if !sourced[g] && !d.Traits[g].Deprecated {
				none = append(none, g)
			}
		}
		slices.Sort(none)
		assert.Equal(t, x.Strs("unsourced"), none, "학습 가능한 특성 무리 중 장수·병종·장비·병법서 어디에서도 얻지 못하는 것")
	})

	t.Run("X-sources-2", func(t *testing.T) {
		x := v6Expect(t, "X-sources-2")
		d := v6StoryData(t)
		chs := v6x2Chapters(d)
		var missing []string
		for _, g := range x.Strs("named") {
			if !v6x2SoldAny(chs, v6x2Manuals(d, g), inAct2) {
				missing = append(missing, g)
			}
		}
		assert.Equal(t, x.Strs("named_not_in_act2"), missing, "D-314 병법서가 공통 2막 상점에 있다")
		for _, g := range x.Strs("new_five") {
			ms := v6x2Manuals(d, g)
			if !assert.NotEmpty(t, ms, "%s 병법서", g) {
				continue
			}
			assert.Equal(t, x.Bool("new_five_in_act1"), v6x2SoldAny(chs, ms, inAct1), "%s %v: 1막 상점", g, ms)
			assert.Equal(t, x.Bool("new_five_in_act2"), v6x2SoldAny(chs, ms, inAct2), "%s %v: 공통 2막 상점", g, ms)
		}
	})

	t.Run("X-relief_support-1", func(t *testing.T) {
		x := v6Expect(t, "X-relief_support-1")
		d := v6StoryData(t)
		chs := v6x2Chapters(d)
		ms := v6x2Manuals(d, "relief_support")
		require.NotEmpty(t, ms, "구휼지원 병법서")
		for _, m := range ms {
			assert.Equal(t, x.Str("teaches"), d.Items[m].Trait, "%s가 가르치는 단계", m)
		}
		var act1 []v6x2Chapter
		for _, c := range chs {
			if strings.HasPrefix(c.Act, "1막") {
				act1 = append(act1, c)
			}
		}
		require.NotEmpty(t, act1)
		late := v6x2SoldAny(act1, ms, func(i int, _ v6x2Chapter) bool { return i >= len(act1)/2 })
		assert.Equal(t, x.Bool("act1_late"), late, "1막 후반(1막 장의 뒤 절반, %s~%s) 상점", act1[len(act1)/2].ID, act1[len(act1)-1].ID)
		assert.Equal(t, x.Bool("act2"), v6x2SoldAny(chs, ms, inAct2), "공통 2막 상점")
	})
}
