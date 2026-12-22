package gui

import (
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/scenemap"
)

// postReach is how far, in small tiles, a person may stand from the footprint of the object they keep (Post).
const postReach = 3

// frontGateReach is the same for someone inside a gate of a front wall: standing any closer, the wall hides them
// (TestExplorePeopleAreSeen).
const frontGateReach = 5

// postNames are the words of a shown name that say the person keeps a gate or a door: they must name it by Post.
var postNames = []string{"문지기", "궁문", "성문"}

// A person who belongs to a building names it by Post, and stands beside it: within postReach small tiles of its
// footprint (frontGateReach inside a front gate). Gate guards and doorkeepers on a street (a map with buildings' doors) must have one.
func TestExplorePeopleStandByTheirPost(t *testing.T) {
	g := sceneDemo(t).g
	for _, name := range slices.Sorted(maps.Keys(g.S.Data.Explores)) {
		x := g.S.Data.Explores[name]
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			art := g.assets.Maps[a.Map]
			if art == nil || art.SceneMap == nil {
				continue
			}
			street := slices.ContainsFunc(art.SceneMap.Exits, func(e scenemap.Exit) bool { return e.Door })
			for _, key := range slices.Sorted(maps.Keys(a.People)) {
				p := a.People[key]
				if p.Post == nil {
					if !street {
						continue
					}
					shown := content.PersonName(key)
					assert.False(t, slices.ContainsFunc(postNames, func(w string) bool { return strings.Contains(shown, w) }),
						"%s/%s: %s keeps a gate or a door but names no Post", name, aid, key)
					continue
				}
				box, ok := objectBox(art.SceneMap, g.assets.SceneRules, *p.Post)
				if !assert.True(t, ok, "%s/%s: %s's Post %v is no object of %s", name, aid, key, *p.Post, a.Map) {
					continue
				}
				u, v := float64(p.At[0])+.5, float64(p.At[1])+.5
				gap := math.Max(math.Max(box[0]-u, u-box[2]), math.Max(box[1]-v, v-box[3]))
				post := art.SceneMap.Objects[int(box[4])].Name
				reach := postReach
				if strings.HasPrefix(post, "sgate") && (u < box[0] || v < box[1]) {
					reach = frontGateReach
				}
				assert.LessOrEqual(t, gap, float64(reach), "%s/%s: %s at %v stands %.1f small tiles from the %s it keeps at %v",
					name, aid, key, p.At, gap, post, *p.Post)
			}
		}
	}
}

// objectBox is the footprint [u0, v0, u1, v1, index] of the map's object anchored at at: a point at its anchor when
// the object has none (a gate).
func objectBox(m *scenemap.Map, c *scenemap.Catalog, at [2]int) ([5]float64, bool) {
	for i, ob := range m.Objects {
		if ob.U != at[0] || ob.V != at[1] || strings.Contains(ob.Name, "wall") {
			continue
		}
		f := c.Footprint(ob.Name)
		cu := float64(ob.U) + .5 + float64(ob.DX)/32 + float64(ob.DY)/16
		cv := float64(ob.V) + .5 - float64(ob.DX)/32 + float64(ob.DY)/16
		return [5]float64{cu + f[0], cv + f[1], cu + f[0] + f[2], cv + f[1] + f[3], float64(i)}, true
	}
	return [5]float64{}, false
}

// A back node puts the hero where the event left off: on open ground of its area, and, when the event took place in
// one of the walk's areas (the scene's Place is that area's Name), in that area; when it took place behind one of
// the area's exits (the Place ends in the exit's Name, "허도 · 관청"), at that exit.
func TestExploreBackSpots(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	data := g.S.Data
	for _, c := range data.Chapters {
		var walks []*content.Explore
		for _, id := range c.Nodes {
			if n := data.Node(id); n.Kind == "explore" && data.Explores[n.Explore] != nil {
				walks = append(walks, data.Explores[n.Explore])
			}
		}
		place := ""
		for _, id := range c.Events {
			n := data.Node(id)
			if n.Kind == "scene" {
				place = n.Place
			}
			if n.Kind != "back" || n.Area == "" {
				continue
			}
			for _, x := range walks {
				a := x.Areas[n.Area]
				if a == nil {
					continue
				}
				for aid, b := range x.Areas {
					assert.False(t, b.Name == place && aid != n.Area, "%s: the event at %q goes back to %s, not to area %s where it took place", id, place, n.Area, aid)
				}
				if n.At == nil {
					continue
				}
				at := *n.At
				if art := g.assets.Maps[a.Map]; art != nil && art.SceneMap != nil {
					w := scenemap.Walkable(art.SceneMap, g.assets.SceneRules)
					assert.True(t, w.Open(at[0], at[1]), "%s: %s %v is no open ground", id, n.Area, at)
				}
				suffix := place[strings.LastIndex(place, "·")+1:]
				best := math.MaxInt
				for _, e := range a.Exits {
					if strings.TrimSpace(suffix) == e.Name {
						best = min(best, abs(e.At[0]-at[0])+abs(e.At[1]-at[1]))
					}
				}
				assert.True(t, best == math.MaxInt || best <= 4, "%s: the event at %q goes back to %v, %d small tiles from that exit", id, place, at, best)
			}
		}
	}
}
