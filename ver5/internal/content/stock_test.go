package content

import (
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stockData is a story of walks a1 and a2 (chapter 1), b (2), c (3), then two tellings of the ending: t1 (4) and t2 (5).
func stockData() *Data {
	walk := func(shops ...string) *Explore {
		people := map[string]*ExplorePerson{}
		for i, s := range shops {
			people[string(rune('a'+i))] = &ExplorePerson{Shop: s}
		}
		return &Explore{Areas: map[string]*ExploreArea{"town": {People: people}}}
	}
	d := &Data{
		Chapters: []Chapter{
			{ID: "1", Nodes: []string{"a1", "a2"}},
			{ID: "2", Nodes: []string{"b"}},
			{ID: "3", Nodes: []string{"c"}},
			{ID: "4", Act: "2막-연의", Nodes: []string{"t1"}},
			{ID: "5", Act: "2막-가상", Nodes: []string{"t2"}},
		},
		Nodes: []Node{
			{ID: "a1", Kind: "explore", Explore: "xa1"}, {ID: "a2", Kind: "explore", Explore: "xa2"},
			{ID: "b", Kind: "explore", Explore: "xb"}, {ID: "c", Kind: "explore", Explore: "xc"},
			{ID: "t1", Kind: "explore", Explore: "xt1"}, {ID: "t2", Kind: "explore", Explore: "xt2"},
		},
		Explores: map[string]*Explore{
			"xa1": walk("base"), "xa2": walk("base"),
			"xb": walk("base_plus"), "xc": walk("base_plus", "later"),
			"xt1": walk("tell1"), "xt2": walk("tell2"),
		},
		Shops: map[string]Shop{
			"base":      {Items: []string{"rice", "tea"}},
			"base_plus": {Items: []string{"rice", "tea", "wine"}},
			"later":     {Items: []string{"rice", "wine", "silk"}},
			"tell1":     {Items: []string{"rice", "gem", "jade"}},
			"tell2":     {Items: []string{"rice", "gem", "jade"}},
		},
	}
	return d
}

func TestNewStockIsWhatNoEarlierWalkSold(t *testing.T) {
	d := stockData()
	cases := []struct {
		name, file, shop string
		want             []string
	}{
		{"the opening stock is not news", "xa1", "base", nil},
		{"the first chapter's later walk is no news either", "xa2", "base", nil},
		{"a good first sold in chapter 2", "xb", "base_plus", []string{"wine"}},
		{"the same shop again is not news", "xc", "base_plus", nil},
		{"another shop with an old and a new good", "xc", "later", []string{"silk"}},
		{"a telling of the ending", "xt1", "tell1", []string{"gem", "jade"}},
		{"the other telling does not count the first as earlier", "xt2", "tell2", []string{"gem", "jade"}},
		{"a walk no chapter opens", "nowhere", "base_plus", nil},
	}
	d.Explores["nowhere"] = d.Explores["xb"]
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, d.NewStock(c.file, c.shop))
		})
	}
}

func TestNewStockOfAWalkWithTwoShopsOfNewGoods(t *testing.T) {
	d := stockData()
	d.Explores["xc"].Areas["town"].People["c"] = &ExplorePerson{Shop: "tell1"}
	assert.Equal(t, []string{"gem", "jade"}, d.NewStock("xc", "tell1"))
	assert.Equal(t, []string{"silk"}, d.NewStock("xc", "later"), "a good both of the walk's shops sell is new in both")
}

func TestNewStockNodeOrderInAChapter(t *testing.T) {
	d := stockData()
	d.Chapters[1].Nodes = []string{"b", "c"}
	d.Chapters[2].Nodes = nil
	assert.Equal(t, []string{"wine"}, d.NewStock("xb", "base_plus"))
	assert.Equal(t, []string{"silk"}, d.NewStock("xc", "later"), "wine was sold by the walk before it in the chapter")
}

func TestNewStockInTheRealStory(t *testing.T) {
	d, err := LoadScenario("../../assets/data", "hero")
	require.NoError(t, err)
	got := map[string][]string{}
	for file := range d.Explores {
		for _, a := range d.Explores[file].Areas {
			for _, p := range a.People {
				if p.Shop != "" {
					if n := d.NewStock(file, p.Shop); len(n) > 0 {
						got[file+"/"+p.Shop] = n
					}
				}
			}
		}
	}
	var keys []string
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := map[string][]string{
		"explore03/luoyang":        {"manual_foresight", "manual_deputy_appoint", "manual_plunder", "manual_focus"},
		"explore03/luoyang_tavern": {"bean", "liquor"},
		"explore08/pingyuan_tools": {"cure_all"},
		"explore14/xuzhou":         {"insu_mid", "manual_relief_support"},
		"explore17/xudu": {"manual_feint", "manual_spell_leech", "manual_cross_shot_art", "manual_liaolai", "manual_battle_will", "manual_reversal", "manual_victory_surge", "manual_exposed_gap", "manual_lure",
			"manual_ward_physical", "manual_ward_magic", "manual_xushi", "manual_fire_arrow_art", "manual_extend_prep", "manual_agility_increase", "manual_close_shot", "manual_pierce", "manual_venom", "manual_shift_blame", "manual_spell_disarm", "manual_spell_seal",
			"manual_charge", "manual_confusion_debate", "manual_deep_scheme", "manual_dense_fire", "manual_ethical_renewal", "manual_fire_god", "manual_flying_general", "manual_mobile_tactics", "manual_morale_increase", "manual_opening", "manual_shield_art", "manual_still_recovery", "manual_stratagem", "manual_strict_order", "manual_suppressing_shot_xhy"},
		"explore17/xudu_tavern":                      {"barley", "dry_ration", "fine_liquor"},
		"explore18/xiapi":                            {"manual_vanguard", "manual_pursuit", "manual_horse_archery", "manual_missile_immunity"},
		"explore19_ye/weapons_iron":                  {"iron_sword", "iron_spear", "long_bow", "leather_gloves", "bronze_armor", "leather_clothes"},
		"explore19_ye/ye":                            {"manual_four_generations", "manual_tenacity", "manual_retaliate", "manual_noble_house"},
		"explore22_xiangyang/xiangyang":              {"manual_blood_pay", "manual_diamond", "manual_taoism", "manual_mind_aura"},
		"explore28r_jiangxia/jiangxia":               {"rice", "hubing", "baijiu", "insu_high", "manual_inspire_prep", "manual_stance_prep", "manual_spell_reflect", "manual_rapid_growth"},
		"explore28v_xiangyang/xiangyang_tavern_act3": {"rice", "hubing", "baijiu"},
		"explore29r_jiangling/weapons_steel":         {"steel_sword", "steel_spear", "steel_bow", "iron_gloves", "iron_armor", "tiger_skin"},
		"explore29v_xiangyang/weapons_steel":         {"steel_sword", "steel_spear", "steel_bow", "iron_gloves", "iron_armor", "tiger_skin"},
		"explore31v_chengdu/chengdu":                 {"manual_inspire_prep", "manual_stance_prep", "manual_spell_reflect", "manual_rapid_growth"},
	}
	assert.Equal(t, want, got, "every first sale of the story; keys: %v", keys)
}

// TestShopsKeepWhatWasSoldBefore: once a good is on sale, every later walk of the same telling that has shops keeps
// selling it (everything from Xuzhou on: the mid insu, the high insu from Jiangxia on), and a tool shop keeps the tools and
// medicine earlier tool shops sold. Walks of a travelling trader's discount (Rate) are the one exception.
func TestShopsKeepWhatWasSoldBefore(t *testing.T) {
	d, err := LoadScenario("../../assets/data", "hero")
	require.NoError(t, err)
	kept := []string{"ration_bag", "route_map", "war_horse", "cure_all", "insu_mid", "insu_high"}
	sells := func(file string, only func(Shop) bool) map[string]bool {
		out := map[string]bool{}
		for _, a := range d.Explores[file].Areas {
			for _, p := range a.People {
				if s := d.Shops[p.Shop]; p.Shop != "" && only(s) {
					for _, id := range s.Items {
						out[id] = true
					}
				}
			}
		}
		return out
	}
	any := func(Shop) bool { return true }
	notRate := func(s Shop) bool { return s.Rate == 0 }
	walks := d.walkRefs()
	from := slices.IndexFunc(walks, func(w walkRef) bool { return w.file == "explore14" })
	for _, w := range walks[from:] {
		have := sells(w.file, any)
		if len(have) == 0 || len(sells(w.file, notRate)) == 0 {
			continue
		}
		for _, id := range kept {
			for _, e := range walks[from:] {
				if e.file != w.file && d.before(e, w) && sells(e.file, notRate)[id] && !sells(w.file, notRate)[id] {
					t.Errorf("%s sells no %s, but %s did before it", w.file, id, e.file)
					break
				}
			}
		}
	}
}
