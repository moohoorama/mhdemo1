package core

import (
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// walkNodeOf is the story node whose walk opens explore file.
func walkNodeOf(d *content.Data, file string) string {
	for _, n := range d.Nodes {
		if n.Kind == "explore" && n.Explore == file {
			return n.ID
		}
	}
	return ""
}

// walkAt starts a game at the start of the chapter that has the walk of explore file and plays the story on to it.
func walkAt(t *testing.T, d *content.Data, file string) *Engine {
	t.Helper()
	node := walkNodeOf(d, file)
	start := d.Chapters[d.ChapterIndex(node)].Nodes[0]
	e, err := NewAt(d, 1, start, "normal")
	require.NoError(t, err)
	for i := 0; i < 80 && !(e.Walking() && e.state.Explore == node); i++ {
		for _, id := range e.Observe().Learning {
			applyOK(t, e, Command{Kind: "learn_close", Actor: id})
		}
		if e.Walking() {
			for _, c := range e.ExploreNext() {
				applyOK(t, e, c)
			}
			continue
		}
		if e.Observe().Phase != "scenario" {
			break
		}
		next(t, e)
	}
	if !(e.Walking() && e.state.Explore == node) {
		e, err = NewAt(d, 1, node, "normal")
		require.NoError(t, err)
	}
	for _, id := range e.Observe().Learning {
		applyOK(t, e, Command{Kind: "learn_close", Actor: id})
	}
	require.True(t, e.Walking() && e.state.Explore == node, "the story reaches %s", node)
	return e
}

// areaPath is the areas to pass from one area of a walk to another through its exits, the first being from.
func areaPath(x *content.Explore, from, to string) []string {
	prev := map[string]string{from: ""}
	queue := []string{from}
	for len(queue) > 0 {
		at := queue[0]
		queue = queue[1:]
		if at == to {
			var path []string
			for a := to; a != ""; a = prev[a] {
				path = append([]string{a}, path...)
			}
			return path
		}
		for _, e := range x.Areas[at].Exits {
			if _, seen := prev[e.To]; e.To != "" && !seen {
				prev[e.To] = at
				queue = append(queue, e.To)
			}
		}
	}
	return nil
}

// walkTo takes the hero through the exits to area.
func walkTo(t *testing.T, e *Engine, area string) {
	t.Helper()
	x := e.ExploreFile()
	path := areaPath(x, e.Observe().Spot.Area, area)
	require.NotEmpty(t, path, "no way to %s", area)
	for i := 1; i < len(path); i++ {
		at := x.Arrival(path[i], path[i-1])
		applyOK(t, e, Command{Kind: "walk", Option: path[i], X: at.At[0], Y: at.At[1], Target: at.Face})
	}
}

// cryingShop is a shop with new stock in a walk, who tells of it, and where.
type cryingShop struct{ file, shop, area, room string }

func cryingShops(d *content.Data) []cryingShop {
	var out []cryingShop
	files := make([]string, 0, len(d.Explores))
	for f := range d.Explores {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		for name, a := range d.Explores[f].Areas {
			for _, p := range a.People {
				if shop, ok := strings.CutPrefix(p.Notice, "shop:"); ok {
					out = append(out, cryingShop{file: f, shop: shop, area: name})
				}
			}
		}
	}
	for i, c := range out {
		for name, a := range d.Explores[c.file].Areas {
			for _, p := range a.People {
				if p.Shop == c.shop {
					out[i].room = name
				}
			}
		}
	}
	return out
}

// TestNewStockIsToldOutdoorsAndSoldInside plays the real story's walks: where a shop sells goods no earlier walk
// sold, the hero finds someone outdoors near its door whose bubbles name every new good, who answers when talked to
// (explaining what each one is for, with no price or amount that a rebalance would make wrong), and the shop, entered, sells each of them.
func TestNewStockIsToldOutdoorsAndSoldInside(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	want := map[string][]string{
		"explore03/luoyang":        {"병법서·군략", "병법서·부관임명", "병법서·탈취", "병법서·속공"},
		"explore03/luoyang_tavern": {"콩", "술"},
		"explore08/pingyuan_tools": {"만능약"},
		"explore14/xuzhou":         {"중급 인수", "병법서·구휼지원"},
		"explore17/xudu": {"병법서·문무겸비", "병법서·유계", "병법서·범위사격", "병법서·료래", "병법서·전의", "병법서·반전", "병법서·승세", "병법서·허점", "병법서·유인",
			"병법서·방호", "병법서·방책", "병법서·허실", "병법서·화시", "병법서·사거리 확장", "병법서·순발력 증가", "병법서·근접사격", "병법서·찔러공격", "병법서·독공", "병법서·전가", "병법서·봉격", "병법서·봉책",
			"병법서·돌격", "병법서·논변", "병법서·심모", "병법서·밀집사격", "병법서·교화", "병법서·화신", "병법서·비장", "병법서·기동전술", "병법서·사기 증가", "병법서·개전", "병법서·방패술", "병법서·지구전", "병법서·혼란", "병법서·엄명", "병법서·저지"},
		"explore17/xudu_tavern":                      {"보리", "건량", "특급주"},
		"explore18/xiapi":                            {"병법서·기합", "병법서·추살", "병법서·기사", "병법서·필살"},
		"explore19_ye/weapons_iron":                  {"철검", "철창", "대궁", "가죽장갑", "구리갑옷", "가죽옷"},
		"explore19_ye/ye":                            {"병법서·밀집대형", "병법서·집요", "병법서·응징", "병법서·명가"},
		"explore22_xiangyang/xiangyang":              {"병법서·고육", "병법서·금강", "병법서·도술", "병법서·학익진"},
		"explore28v_xiangyang/xiangyang_tavern_act3": {"쌀", "호병", "빼갈"},
		"explore29v_xiangyang/weapons_steel":         {"강검", "강창", "강궁", "철장갑", "철갑옷", "호피복"},
		"explore31v_chengdu/chengdu":                 {"병법서·치명타부여", "병법서·타격범위 변경", "병법서·반계", "병법서·박학"},
	}
	var seen []string
	for _, c := range cryingShops(d) {
		key := c.file + "/" + c.shop
		seen = append(seen, key)
		names, ok := want[key]
		require.True(t, ok, "%s tells of a shop that has nothing new in this walk", key)
		t.Run(key, func(t *testing.T) {
			stock := d.NewStock(c.file, c.shop)
			require.Len(t, stock, len(names))
			for i, id := range stock {
				assert.Equal(t, names[i], d.StockName(id))
			}

			e := walkAt(t, d, c.file)

			walkTo(t, e, c.area)
			street := e.ExploreFile().Areas[c.area]
			var crier string
			for k, p := range street.People {
				if p.Notice == "shop:"+c.shop {
					crier = k
				}
			}
			require.NotEmpty(t, crier)
			assert.Equal(t, "talk", visitors(e)[crier], "the crier is there to be talked to")
			_, err = e.Apply(Command{Kind: "talk", Target: crier})
			assert.EqualError(t, err, "NothingToSay", "what the crier says is the walk's talk, not an event")

			p := street.People[crier]
			chatter := d.CrierChatter(c.file, p)
			var said []string
			for _, l := range d.CrierTalk(c.file, crier, p) {
				said = append(said, l[1])
			}
			for _, id := range stock {
				name := d.StockName(id)
				assert.Contains(t, strings.ReplaceAll(chatter, " ", ""), strings.ReplaceAll(name, " ", ""), "bubbles name %s", name)
				i := slices.IndexFunc(said, func(s string) bool {
					return strings.Contains(strings.ReplaceAll(s, " ", ""), strings.ReplaceAll(name, " ", ""))
				})
				require.GreaterOrEqual(t, i, 0, "talking explains %s", name)
			}

			for _, text := range append(slices.Clone(said), strings.Split(chatter, "|")...) {
				assert.NotRegexp(t, `[0-9０-９]`, text, "a crier's words state no number")
			}

			walkTo(t, e, c.room)
			var keeper string
			for k, p := range e.ExploreFile().Areas[c.room].People {
				if p.Shop == c.shop {
					keeper = k
				}
			}
			assert.Equal(t, "shop", visitors(e)[keeper])
			e.state.Money = 1_000_000
			for _, id := range stock {
				applyOK(t, e, Command{Kind: "buy", Target: keeper, Item: id, Count: 1})
			}
		})
	}
	var wantKeys []string
	for k := range want {
		wantKeys = append(wantKeys, k)
	}
	sort.Strings(wantKeys)
	sort.Strings(seen)
	assert.Equal(t, wantKeys, seen, "every first sale has its crier, and nothing else has")
}

// TestAShopSeenAgainIsNotCriedAgain: Xiapi in chapter 18 has its own tavern (selling what Xuzhou tavern sold, so nothing is cried again),
// while its separated tool shop (xiapi) debuts four new manuals and cries only those.
func TestAShopSeenAgainIsNotCriedAgain(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	assert.NotEmpty(t, d.NewStock("explore14", "xuzhou"))
	assert.NotEmpty(t, d.NewStock("explore18", "xiapi"))
	assert.Empty(t, d.NewStock("explore18", "xiapi_tavern"))
	for _, a := range d.Explores["explore18"].Areas {
		for k, p := range a.People {
			if strings.HasPrefix(p.Notice, "shop:") {
				assert.Equal(t, "shop:xiapi", p.Notice, "%s cries goods the walk before sold", k)
			}
		}
	}
}

func TestCrierAutoLineAdaptsToRandomizedManuals(t *testing.T) {
	base, err := content.Load("../../assets/data")
	require.NoError(t, err)
	randData := base.ForRandom(content.RandomOptions{Seed: "42"})
	for _, tc := range []struct{ file, area, shop string }{
		{"explore03", "street", "luoyang"},
		{"explore18", "town", "xiapi"},
	} {
		crier := randData.Explores[tc.file].Areas[tc.area].People["도구점 점원"]
		require.NotNil(t, crier)
		chatter := randData.CrierChatter(tc.file, crier)
		talk := randData.CrierTalk(tc.file, "도구점 점원", crier)
		var said []string
		for _, l := range talk {
			said = append(said, l[1])
		}
		for _, id := range randData.NewStock(tc.file, tc.shop) {
			name := randData.StockName(id)
			assert.Contains(t, chatter, name)
			assert.Contains(t, strings.Join(said, " "), name)
		}
	}
}
