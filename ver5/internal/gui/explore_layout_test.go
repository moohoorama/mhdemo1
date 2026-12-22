package gui

import (
	"fmt"
	"image"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/scenes"
)

// phoneDemo is the game on a phone's screen, shared by the tests that lay out the people of the explore areas.
func phoneDemo(t *testing.T) *Demo {
	t.Helper()
	d, err := loadPhoneDemo()
	require.NoError(t, err)
	return d
}

var loadPhoneDemo = sync.OnceValues(func() (*Demo, error) {
	d, err := NewDemo("../..", DemoOptions{Name: "hudpanel"})
	if err == nil {
		d.g.fit(2400, 1080)
		d.g.S.Settings.UIScale = 160
	}
	return d, err
})

// TestExplorePeopleApart lays out every area of every walk with all its people at their places and fails where two
// who can stand there at once are hard to tell apart for a finger: the figure behind is mostly hidden by the one in
// front, their name plates cover each other, or one covers an exit's plate. People whose conditions cannot hold
// together (flag:x and !flag:x, or the same person's other stand) are not compared.
func TestExplorePeopleApart(t *testing.T) {
	g := phoneDemo(t).g
	for _, name := range slices.Sorted(maps.Keys(g.S.Data.Explores)) {
		x := g.S.Data.Explores[name]
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			if art := g.assets.Maps[a.Map]; art == nil || art.SceneMap == nil {
				continue
			}
			t.Run(name+"/"+aid, func(t *testing.T) {
				for _, f := range exploreCrowding(g, a) {
					t.Error(f)
				}
			})
		}
	}
}

// TestExplorePeopleSpaced fails where two people who can stand in an area at once are laid out on small tiles next
// to each other (a side or a corner): every pair keeps at least one small tile between them, so that neither the
// figures nor the name plates pile up when the area opens. They may come close later, walking about.
func TestExplorePeopleSpaced(t *testing.T) {
	d := phoneDemo(t)
	for _, name := range slices.Sorted(maps.Keys(d.g.S.Data.Explores)) {
		x := d.g.S.Data.Explores[name]
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			keys := slices.Sorted(maps.Keys(a.People))
			for i, k1 := range keys {
				for _, k2 := range keys[i+1:] {
					p, q := a.People[k1], a.People[k2]
					if !together(p, q, k1, k2) {
						continue
					}
					assert.GreaterOrEqual(t, max(abs(p.At[0]-q.At[0]), abs(p.At[1]-q.At[1])), 2,
						"%s/%s: %s %v and %s %v stand on neighbouring small tiles", name, aid, k1, p.At, k2, q.At)
				}
			}
		}
	}
}

// TestExploreShopHawkersNearDoor checks that every shop crier (Notice: "shop:<id>") stands right beside
// the shop's entrance (Manhattan distance <= 2 in small tiles).
func TestExploreShopHawkersNearDoor(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "hudpanel"})
	require.NoError(t, err)
	for _, name := range slices.Sorted(maps.Keys(d.g.S.Data.Explores)) {
		x := d.g.S.Data.Explores[name]
		shopArea := map[string]string{}
		for aid, a := range x.Areas {
			for _, p := range a.People {
				if p.Shop != "" {
					shopArea[p.Shop] = aid
				}
			}
		}
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			for _, k := range slices.Sorted(maps.Keys(a.People)) {
				p := a.People[k]
				sid, ok := strings.CutPrefix(p.Notice, "shop:")
				if !ok {
					continue
				}
				target := shopArea[sid]
				for _, e := range a.Exits {
					if e.To != target {
						continue
					}
					dist := abs(p.At[0]-e.At[0]) + abs(p.At[1]-e.At[1])
					assert.LessOrEqual(t, dist, 2,
						"%s/%s: %s %v is too far from %s %v (manhattan %d > 2)", name, aid, k, p.At, e.Name, e.At, dist)
				}
			}
		}
	}
}

// exploreBody is a person's figure (canvas px, what a click picks) and name plate (UI px).
type exploreBody struct {
	key   string
	box   [4]float64
	plate image.Rectangle
	named bool
}

func exploreCrowding(g *Game, a *content.ExploreArea) []string {
	def := &scenes.Scene{ID: "check", Map: a.Map, Cast: map[string]scenes.Actor{}}
	keys := slices.Sorted(maps.Keys(a.People))
	cast := map[string]string{}
	for i, k := range keys {
		p := a.People[k]
		ck := fmt.Sprintf("%s#%d", content.PersonName(k), i)
		cast[k] = ck
		u, v := smallTile(p.At).cell()
		def.Cast[ck] = scenes.Actor{At: []float64{u, v}, Face: p.Face, Faction: p.Faction, Sprite: p.Sprite, Pose: p.Pose}
	}
	g.openScene(def)
	g.zoom = 2
	if a.Zoom >= 1 {
		g.zoom = a.Zoom
	}
	plateAt := func(name string, x, y float64) image.Rectangle {
		sx, sy := worldToUI(g.toScreen(x, y))
		tw := measure(name, g.serif(15, 800))
		return image.Rect(int(sx-tw/2-10), int(sy-26), int(sx+tw/2+10), int(sy-2))
	}
	bodies := map[string]exploreBody{}
	for _, k := range keys {
		v := g.scene.actors[cast[k]]
		if v == nil {
			continue
		}
		fx, fy := g.field.Center(v.u, v.v)
		bodies[k] = exploreBody{key: k, box: [4]float64{fx - 12, fy - v.lift - v.top, fx + 12, fy + 6},
			plate: plateAt(content.PersonName(k), fx, fy-v.lift-v.top-4), named: !strings.Contains(k, "#") || talkable(a.People[k])}
	}
	var found []string
	for i, k1 := range keys {
		for _, k2 := range keys[i+1:] {
			b1, ok1 := bodies[k1]
			b2, ok2 := bodies[k2]
			if !ok1 || !ok2 || !together(a.People[k1], a.People[k2], k1, k2) {
				continue
			}
			if !b1.named && !b2.named {
				continue
			}
			back, front := b1, b2
			if back.box[3] > front.box[3] {
				back, front = front, back
			}
			if hidden := covered(back.box, front.box); hidden > .4 && (back.named || hidden > .7) {
				found = append(found, fmt.Sprintf("%s %v is %.0f%% behind %s %v", back.key, a.People[back.key].At, 100*hidden, front.key, a.People[front.key].At))
			}
			if b1.named && b2.named && b1.plate.Intersect(b2.plate).Dx() > 4 && b1.plate.Intersect(b2.plate).Dy() > 4 {
				found = append(found, fmt.Sprintf("plates of %s %v and %s %v overlap", k1, a.People[k1].At, k2, a.People[k2].At))
			}
		}
	}
	for _, e := range a.Exits {
		px, py := g.exitPlatePoint(e)
		r := plateAt(e.Name, px, py)
		for _, k := range keys {
			b, ok := bodies[k]
			if !ok || !b.named || !openTogether(a.People[k].If, e.If) {
				continue
			}
			if in := b.plate.Intersect(r); in.Dx() > 4 && in.Dy() > 4 {
				found = append(found, fmt.Sprintf("plate of %s %v overlaps exit %s %v", k, a.People[k].At, e.Name, e.At))
			}
			if at := a.People[k].At; e.Object == nil && abs(at[0]-e.At[0]) <= 1 && abs(at[1]-e.At[1]) <= 1 {
				found = append(found, fmt.Sprintf("%s %v stands on exit %s %v", k, at, e.Name, e.At))
			}
		}
	}
	return found
}

// covered is the share of box b hidden by box f.
func covered(b, f [4]float64) float64 {
	w := min(b[2], f[2]) - max(b[0], f[0])
	h := min(b[3], f[3]) - max(b[1], f[1])
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h / ((b[2] - b[0]) * (b[3] - b[1]))
}

// together reports whether two people of an area may stand there at once.
func together(p, q *content.ExplorePerson, k1, k2 string) bool {
	stand := func(k string) string { k, _, _ = strings.Cut(k, "@"); return k } // an extra's other stand is the same extra
	named := !strings.Contains(k1, "#") && !strings.Contains(k2, "#")          // 피난민 and 피난민#1 are two people
	if named && content.PersonName(k1) == content.PersonName(k2) || stand(k1) == stand(k2) {
		return false
	}
	return openTogether(p.If, q.If)
}

func openTogether(a, b []string) bool {
	for _, c := range a {
		for _, d := range b {
			if c == "!"+d || d == "!"+c {
				return false
			}
		}
	}
	return true
}

// TestExploreExitPlatesOnBuildings checks that the plate of every exit into a building stands on the building's
// picture, not on the bare ground before a yard or a gate where its door spot may lie.
func TestExploreExitPlatesOnBuildings(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "hudpanel"})
	require.NoError(t, err)
	g := d.g
	for _, name := range slices.Sorted(maps.Keys(g.S.Data.Explores)) {
		x := g.S.Data.Explores[name]
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			if art := g.assets.Maps[a.Map]; art == nil || art.SceneMap == nil {
				continue
			}
			g.openScene(&scenes.Scene{ID: "check", Map: a.Map, Cast: map[string]scenes.Actor{}})
			for _, e := range a.Exits {
				if e.Object == nil {
					continue
				}
				r, ok := g.objectRect(*e.Object)
				if !assert.True(t, ok, "%s/%s: exit %s names no object at %v", name, aid, e.Name, *e.Object) {
					continue
				}
				px, py := g.exitPlatePoint(e)
				assert.True(t, image.Pt(int(px), int(py)).In(r), "%s/%s: plate of %s at (%.0f, %.0f) is off its building %v", name, aid, e.Name, px, py, r)
			}
		}
	}
}

// chatterSeconds is how long the murmur of every area is played out: long enough for each pair's beats to drift
// through every offset.
const chatterSeconds = 120

// chatterTick is the step the murmur is played in.
const chatterTick = 1.0 / 30

// TestExploreChatterBubblesDoNotOverlap plays out the murmur (Chatter) of every area of every walk for two minutes
// as the scene screen would, with the balloons laid where they stand on the screen, and fails when two people who
// can stand there at once have balloons up together that cover each other, or when someone is kept from speaking by
// the others.
func TestExploreChatterBubblesDoNotOverlap(t *testing.T) {
	g := phoneDemo(t).g
	for _, name := range slices.Sorted(maps.Keys(g.S.Data.Explores)) {
		x := g.S.Data.Explores[name]
		for _, aid := range slices.Sorted(maps.Keys(x.Areas)) {
			a := x.Areas[aid]
			if art := g.assets.Maps[a.Map]; art == nil || art.SceneMap == nil {
				continue
			}
			t.Run(name+"/"+aid, func(t *testing.T) {
				for _, f := range chatterOverlaps(g, a) {
					t.Error(f)
				}
			})
		}
	}
}

// chatterOverlaps plays the area's murmur and lists the balloons that overlap in time and place.
func chatterOverlaps(g *Game, a *content.ExploreArea) []string {
	def := &scenes.Scene{ID: "check", Map: a.Map, Cast: map[string]scenes.Actor{}}
	keys := slices.Sorted(maps.Keys(a.People))
	ids := map[string]string{}
	for _, k := range keys {
		p := a.People[k]
		id := content.PersonName(k)
		if strings.Contains(k, "#") {
			id = k
		}
		ids[k] = id
		u, v := smallTile(p.At).cell()
		def.Cast[id] = scenes.Actor{At: []float64{u, v}, Face: p.Face, Faction: p.Faction, Sprite: p.Sprite, Pose: p.Pose}
	}
	g.openScene(def)
	g.zoom = 2
	if a.Zoom >= 1 {
		g.zoom = a.Zoom
	}
	type speaker struct {
		key  string
		line *chatterLine
		till float64
		rect image.Rectangle
		n    int
	}
	var talkers []*speaker
	for _, k := range keys {
		if p := a.People[k]; p.Chatter != "" {
			talkers = append(talkers, &speaker{key: k, line: &chatterLine{id: ids[k], lines: strings.Split(p.Chatter, "|"), t: chatStart(scenes.Step{}, len(talkers))}})
		}
	}
	var found []string
	reported := map[string]bool{}
	apart := func(p, q *speaker) bool { return p == q || !together(a.People[p.key], a.People[q.key], p.key, q.key) }
	for now := 0.0; now < chatterSeconds; now += chatterTick {
		for _, s := range talkers {
			if s.till <= now {
				s.till = 0
			}
			if s.line.t -= chatterTick; s.line.t > 0 || s.till > 0 {
				continue
			}
			v := g.scene.actors[ids[s.key]]
			clear := func(text string) bool {
				r := g.bubbleRect(v, text)
				return !slices.ContainsFunc(talkers, func(o *speaker) bool { return !apart(s, o) && o.till > 0 && o.rect.Overlaps(r) })
			}
			if text, spoke := s.line.speak(clear); spoke {
				s.till, s.rect = now+chatterLife, g.bubbleRect(v, text)
				s.n++
				for _, o := range talkers {
					if !apart(s, o) && o.till > 0 && o.rect.Overlaps(s.rect) && !reported[s.key+o.key] && !reported[o.key+s.key] {
						reported[s.key+o.key] = true
						found = append(found, fmt.Sprintf("at %.1fs the balloons of %s %v and %s %v cover each other", now, s.key, a.People[s.key].At, o.key, a.People[o.key].At))
					}
				}
			}
		}
	}
	for _, s := range talkers {
		if float64(s.n) < chatterSeconds/chatterLife/8 {
			found = append(found, fmt.Sprintf("%s %v spoke only %d times in %d seconds", s.key, a.People[s.key].At, s.n, chatterSeconds))
		}
	}
	return found
}
