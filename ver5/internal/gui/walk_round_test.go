package gui

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/scenemap"
)

// eventWalks are the walks that put people at their places when an event of a walk begins, for each small tile the
// hero can have spoken from (two away from the person, or at the exit), and the people who stay as they stand.
func eventWalks(g *Game, e continuityEdge) (starts []smallTile, plan func(hero smallTile) ([]*placeWalk, map[string][2]float64)) {
	art := g.mapArt(e.area.Map)
	if art == nil || art.SceneMap == nil {
		return nil, nil
	}
	grid := walkGrid{walk: scenemap.Walkable(art.SceneMap, g.assets.SceneRules), blocked: map[smallTile]bool{}}
	stand := map[string][2]float64{}
	for key, p := range e.area.People {
		if contradict(e.when, p.If) {
			continue
		}
		k := content.PersonName(key)
		if strings.Contains(key, "#") {
			k = key
		}
		u, v := smallTile(p.At).cell()
		stand[k], grid.blocked[p.At] = [2]float64{u, v}, true
	}
	_, trigger, _ := strings.Cut(strings.SplitN(e.desc, " -> ", 2)[0], " ") // "explore/area person:name"
	kind, who, _ := strings.Cut(trigger, ":")
	if kind == "person" {
		at := e.area.People[who].At
		for _, d := range smallSteps {
			if t := (smallTile{at[0] + 2*d[0], at[1] + 2*d[1]}); grid.open(t) {
				starts = append(starts, t)
			}
		}
	} else {
		for _, ex := range e.area.Exits {
			if ex.Name == who {
				starts = append(starts, grid.nearestOpen(ex.At))
			}
		}
	}
	placed := settledCast(e.def, e.at)
	return starts, func(hero smallTile) ([]*placeWalk, map[string][2]float64) {
		var walks []*placeWalk
		still := map[string][2]float64{}
		u, v := hero.cell()
		for key, at := range stand {
			still[key] = at
		}
		still[e.hero] = [2]float64{u, v}
		for key, a := range placed {
			if e.def.Cast[key].Stay || len(a.At) != 2 {
				continue
			}
			from, on := still[key]
			switch to := [2]float64{a.At[0], a.At[1]}; {
			case a.Off:
				delete(still, key)
			case !on:
				still[key] = to
			case math.Hypot(to[0]-from[0], to[1]-from[1]) > adoptSame:
				delete(still, key)
				walks = append(walks, &placeWalk{key: key, from: from, to: to})
			}
		}
		return walks, still
	}
}

// brushes are the people a walk comes closer to than room allows on its way, though neither its start nor its end
// is that close to them.
func brushes(w *placeWalk, walks []*placeWalk, still map[string][2]float64) []string {
	var out []string
	length := func(w *placeWalk) (n float64) {
		p := w.from
		for _, q := range w.path {
			n += math.Hypot(q[0]-p[0], q[1]-p[1])
			p = q
		}
		return n
	}
	meet := func(key string, other func(float64) [2]float64) {
		least := bodyRoom
		for _, d := range []float64{0, length(w)} {
			p, q := w.at(d), other(d)
			least = min(least, math.Hypot(p[0]-q[0], p[1]-q[1]))
		}
		for d := 0.0; d < length(w); d += .1 {
			p, q := w.at(d), other(d)
			if math.Hypot(p[0]-q[0], p[1]-q[1]) < least-.01 {
				out = append(out, fmt.Sprintf("%s at (%.2f, %.2f)", key, q[0], q[1]))
				return
			}
		}
	}
	for key, at := range still {
		meet(key, func(float64) [2]float64 { return at })
	}
	for _, o := range walks {
		if o != w {
			meet(o.key+" walking", o.at)
		}
	}
	slices.Sort(out)
	return out
}

// When an event begins, whoever walks to their place goes round the people who stand there and those walking with
// them, wherever the hero spoke from, and over open ground.
func TestEventWalksGoRoundPeople(t *testing.T) {
	g := sceneDemo(t).g
	total, longest := 0, 0.0
	for _, e := range adoptedEdges(t) {
		starts, plan := eventWalks(g, e)
		if len(starts) == 0 {
			continue
		}
		gr := newExitGround(g.mapArt(e.area.Map), g.assets.SceneRules)
		for _, s := range starts {
			walks, still := plan(s)
			var standing [][2]float64
			for _, at := range still {
				standing = append(standing, at)
			}
			slices.SortFunc(walks, func(a, b *placeWalk) int { // as walkToPlaces: the hero last
				if (a.key == e.hero) != (b.key == e.hero) {
					if a.key == e.hero {
						return 1
					}
					return -1
				}
				return strings.Compare(a.key, b.key)
			})
			gr.planWalks(walks, standing)
			total += len(walks)
			for _, w := range walks {
				if b := brushes(w, walks, still); len(b) > 0 {
					t.Errorf("%s from %v: %s, walking to %v, walks through %v", e.desc, s, w.key, w.to, b)
				}
				straight := math.Abs(w.to[0]-w.from[0]) + math.Abs(w.to[1]-w.from[1])
				length, p := 0.0, w.from
				for _, q := range w.path {
					if q != w.to && !gr.stepOpen(p, q, smallTileAt(w.from[0], w.from[1])) {
						t.Errorf("%s from %v: %s, walking to %v, crosses closed ground from %v to %v", e.desc, s, w.key, w.to, p, q)
					}
					length += math.Abs(q[0]-p[0]) + math.Abs(q[1]-p[1])
					p = q
				}
				require.Equal(t, w.to, p, e.desc)
				if longest = max(longest, length-straight); length-straight > 4 {
					t.Logf("%s from %v: %s goes %.1f cells for %.1f", e.desc, s, w.key, length, straight)
				}
			}
		}
	}
	require.Positive(t, total)
	t.Logf("%d walks, at most %.1f cells longer than straight", total, longest)
}

// In Xuzhou (chapter 14) somebody walks to and fro on the street the hero takes: the hero turns off round them, or
// they stop short of him, and nobody walks through him.
func TestHeroAndPassersbyGiveWay(t *testing.T) {
	stops := [][2]int{{29, 21}, {29, 6}, {29, 21}, {29, 6}, {29, 21}}
	stage := "start:c14-walk"
	for _, at := range stops {
		stage += fmt.Sprintf(",walk:%d:%d", at[0], at[1])
	}
	least, walked := math.Inf(1), 0.0
	var before continuityActor
	reached := 0
	for i, f := range playContinuity(t, stage, 1500) {
		hero, ok := f.actors["유비"]
		if !ok || f.mode != "walk" {
			continue
		}
		if i > 0 && before != (continuityActor{}) {
			walked += math.Hypot(hero.u-before.u, hero.v-before.v)
		}
		before = hero
		if reached < len(stops) && smallTileAt(hero.u, hero.v) == stops[reached] {
			reached++
		}
		for key, a := range f.actors {
			if key == "유비" || a.gone {
				continue
			}
			d := math.Hypot(a.u-hero.u, a.v-hero.v)
			if least = min(least, d); d < bodyRoom-.05 {
				t.Fatalf("frame %d: %s at (%.2f, %.2f) and the hero at (%.2f, %.2f) stand in each other", f.f, key, a.u, a.v, hero.u, hero.v)
			}
		}
	}
	assert.Equal(t, len(stops), reached, "he gets everywhere he was sent")
	assert.Greater(t, walked, 25.0)
	t.Logf("walked %.0f cells, nobody nearer than %.2f", walked, least)
}

// The hero never begins a walk standing in somebody.
func TestHeroStartsClearOfPeople(t *testing.T) {
	d, err := content.LoadScenario("../../assets/data", "hero")
	require.NoError(t, err)
	for id, x := range d.Explores {
		for who, p := range x.Areas[x.Start.Area].People {
			if u, v := p.At[0]-x.Start.At[0], p.At[1]-x.Start.At[1]; u == 0 && v == 0 {
				t.Errorf("%s: the hero starts at %v, where %s stands", id, x.Start.At, who)
			}
		}
	}
}
