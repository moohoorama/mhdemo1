package maplight

import (
	"cmp"
	"fmt"
	"image"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

// How much of a person may be covered by what is drawn over them: someone with a name is who the player looks at, an
// extra may stand a little into a crowd's scenery, and nobody's face may be covered.
const (
	namedHidden = .35
	extraHidden = .5
	faceHidden  = .5
)

// Where a person standing on a point is on the canvas, from that point: from the head to the shins, and the face.
var (
	bodyBox = image.Rect(-6, -26, 7, -2)
	faceBox = image.Rect(-5, -23, 6, -14)
)

// headDown is how many pixels lower than standing the head of a resting pose is, measured on the sheets.
var headDown = map[string]int{"sit": 3, "throne": 3, "sitground": 6, "exhausted": 6, "kneel": 6, "prostrate": 6}

const riderUp = 10 // how much higher a rider's head is

// lying are the poses that keep to the ground: a body or a sleeper is not looked for.
var lying = map[string]bool{"lie": true, "prone": true, "bed": true, "bed_shut": true}

// meantHidden are the people a scene hides on purpose ("scene/person"), each with the reason.
var meantHidden = map[string]string{}

// TestScenePeopleAreSeen fails a scene that leaves someone standing behind a tree, a wall, a tent or anything else
// drawn over them while a line is spoken. Who stands where comes from the scene's beats, what is drawn over them from
// the order the game draws in (scenemap.Order), how much of them it covers from its picture.
func TestScenePeopleAreSeen(t *testing.T) {
	st := newStage(t)
	book, err := scenes.Load("../../assets/scenes")
	require.NoError(t, err)
	spots, met := 0, map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(book.Scenes)) {
		def := book.Scenes[id]
		m := st.board(t, def.Map)
		if m == nil {
			continue
		}
		bad := map[string]*hiddenSpot{}
		eachStand(def, func(node string, at map[string]stand) {
			for _, who := range slices.Sorted(maps.Keys(at)) {
				s := at[who]
				key := fmt.Sprint(who, s)
				if h, ok := bad[key]; ok {
					if h != nil {
						h.lines++
					}
					continue
				}
				spots++
				bad[key] = nil
				c := st.cover(m, s, st.rides(who, s.sprite))
				if !c.tooMuch(who) {
					continue
				}
				if met[id+"/"+who] = true; meantHidden[id+"/"+who] != "" {
					continue
				}
				bad[key] = &hiddenSpot{node: node, who: who, at: s.at, cover: c, lines: 1, free: st.freeCells(m, who, at)}
			}
		})
		for _, k := range slices.Sorted(maps.Keys(bad)) {
			if h := bad[k]; h != nil {
				t.Errorf("%s (%s) %s: %s at %v is %.0f%% covered (face %.0f%%) by %s for %d lines; seen from %v",
					id, def.Map, h.node, h.who, h.at, 100*h.cover.body, 100*h.cover.face, h.cover.by, h.lines, h.free)
			}
		}
	}
	for who, why := range meantHidden {
		assert.True(t, met[who], "%s (%s) is seen now: take it off meantHidden", who, why)
	}
	require.Positive(t, spots)
	t.Logf("%d scenes, %d places stood on", len(book.Scenes), spots)
}

// TestExplorePeopleAreSeen holds the people of every explore area to the same measure where they stand. Someone who
// walks to and fro (Patrol) is seen as long as one end of the walk is clear. A sprite that does not exist fails
// too: whoever is not in the character data is then not drawn, and the shop they keep cannot be opened.
func TestExplorePeopleAreSeen(t *testing.T) {
	st := newStage(t)
	d, err := content.LoadScenario("../../assets/data", "hero")
	require.NoError(t, err)
	people := 0
	for _, id := range slices.Sorted(maps.Keys(d.Explores)) {
		for _, area := range slices.Sorted(maps.Keys(d.Explores[id].Areas)) {
			a := d.Explores[id].Areas[area]
			m := st.board(t, a.Map)
			if m == nil {
				continue
			}
			for _, who := range slices.Sorted(maps.Keys(a.People)) {
				people++
				p := a.People[who]
				if p.Sprite != "" {
					assert.FileExists(t, "../../assets/sprites/"+p.Sprite+".spr", "%s/%s: no picture for %s", id, area, who)
				}
				stops := [][2]int{p.At}
				if p.Move != nil {
					stops = append(stops, p.Move.Patrol...)
				}
				rider, name := st.rides(who, p.Sprite), content.PersonName(who)
				if strings.Contains(who, "#") {
					name = who
				}
				worst := cover{body: 2}
				for _, at := range stops {
					if c := st.cover(m, stand{tileCell(at), p.Pose, p.Sprite}, rider); c.body < worst.body {
						worst = c
					}
				}
				if worst.tooMuch(name) {
					t.Errorf("%s/%s (%s): %s at %v is %.0f%% covered (face %.0f%%) by %s; seen from %v",
						id, area, a.Map, who, p.At, 100*worst.body, 100*worst.face, worst.by, st.freeTiles(m, a, who, rider))
				}
			}
		}
	}
	require.Positive(t, people)
	t.Logf("%d people", people)
}

// TestCoverFollowsTheDrawingOrder holds the measure to what the game shows around one pine: whoever stands right
// behind it is covered, whoever stands in front of it or well to the side is not.
func TestCoverFollowsTheDrawingOrder(t *testing.T) {
	st := newStage(t)
	m := st.board(t, "S_castle_out_open")
	require.NotNil(t, m)
	var pine *scenemap.Piece
	for i, p := range m.pieces {
		if p.Name == "stree_pine_0" {
			pine = &m.pieces[i]
		}
	}
	require.NotNil(t, pine)
	foot := [2]float64{(float64(pine.At[0]) - .5) / 2, (float64(pine.At[1]) - .5) / 2}
	near := func(d float64) cover {
		return st.cover(m, stand{at: [2]float64{foot[0] + d, foot[1] + d}}, false)
	}
	assert.Greater(t, near(-1).body, .5, "behind it")
	assert.Zero(t, near(1).body, "in front of it")
	assert.Equal(t, pine.Name, near(-1).by)
}

type hiddenSpot struct {
	node, who string
	at        [2]float64
	cover     cover
	lines     int
	free      [][2]float64
}

// stand is where and how someone is while a line is spoken.
type stand struct {
	at           [2]float64
	pose, sprite string
}

// eachStand plays the scene's beats and hands over who stands where at each of its lines.
func eachStand(def *scenes.Scene, visit func(node string, at map[string]stand)) {
	at, cast := map[string]stand{}, map[string]stand{}
	for key, c := range def.Cast {
		cast[key] = stand{pose: c.Pose, sprite: c.Sprite}
		if len(c.At) == 2 {
			cast[key] = stand{[2]float64(c.At), c.Pose, c.Sprite}
			if !c.Off {
				at[key] = cast[key]
			}
		}
	}
	play := func(st scenes.Step) {
		if st.Actor == "" {
			return
		}
		s, here := at[st.Actor]
		if !here {
			s = cast[st.Actor]
		}
		for _, p := range [][]float64{st.Enter, st.Place, st.Move} {
			if len(p) == 2 {
				s.at, here = [2]float64(p), true
			}
		}
		if st.Pose != "" {
			s.pose = st.Pose
		}
		if st.Fall || st.Dead {
			s.pose = "prone"
		}
		if st.Sprite != "" {
			s.sprite = st.Sprite
		}
		cast[st.Actor] = s
		if here {
			at[st.Actor] = s
		}
		if st.Exit || st.Hide {
			delete(at, st.Actor)
		}
		if v, ok := at[st.Strike]; ok && st.Kill {
			v.pose = "prone"
			at[st.Strike] = v
		}
	}
	for _, st := range def.Ambient {
		play(st)
	}
	for _, node := range def.Nodes {
		lines := def.Beats[node]
		if len(lines) == 0 {
			visit(node, at)
		}
		for _, line := range lines {
			for _, group := range line {
				for _, st := range group {
					play(st)
				}
			}
			visit(node, at)
		}
	}
}

// cover is how much of a person's body and face is under what is drawn over them, and what covers the most.
type cover struct {
	body, face float64
	by         string
}

func (c cover) tooMuch(who string) bool {
	limit := namedHidden
	if scenes.Extra(who) {
		limit = extraHidden
	}
	return c.body >= limit || c.face >= faceHidden
}

type stage struct {
	atlas  *Atlas
	data   *content.Data
	names  map[string]string // display name -> character id
	boards map[string]*board
	wide   map[string]bool // sprite -> it is a rider's sheet
}

type board struct {
	*scenemap.Map
	pieces []scenemap.Piece
	foot   *scenemap.Walk
}

var loadStage = sync.OnceValues(func() (*stage, error) {
	a, err := LoadAtlas("../../assets/graphics")
	if err != nil {
		return nil, err
	}
	d, err := content.Load("../../assets/data")
	if err != nil {
		return nil, err
	}
	st := &stage{atlas: a, data: d, names: map[string]string{}, boards: map[string]*board{}, wide: map[string]bool{}}
	for _, id := range slices.Sorted(maps.Keys(d.Characters)) {
		if c := d.Characters[id]; !c.Template && st.names[c.Name] == "" {
			st.names[c.Name] = id
		}
	}
	return st, nil
})

func newStage(t *testing.T) *stage {
	t.Helper()
	st, err := loadStage()
	require.NoError(t, err)
	return st
}

// board is a scene map ready to be measured; nil for one that is not a scene map (format 2).
func (st *stage) board(t *testing.T, id string) *board {
	t.Helper()
	if b, ok := st.boards[id]; ok {
		return b
	}
	st.boards[id] = nil
	raw, err := os.ReadFile(filepath.Join("../../assets/graphics/maps", id+".json"))
	if os.IsNotExist(err) {
		return nil
	}
	require.NoError(t, err)
	m, ok, err := scenemap.Parse(raw)
	require.NoError(t, err, id)
	if !ok {
		return nil
	}
	plan, err := scenemap.Build(m, st.atlas.Catalog, scenemap.Options{})
	require.NoError(t, err, id)
	st.boards[id] = &board{m, plan.Pieces(), scenemap.Footing(m, st.atlas.Catalog)}
	return st.boards[id]
}

// rides reports whether the cast member sits on a horse in the sheet the game gives it (sceneArtIn in internal/gui).
func (st *stage) rides(who, pick string) bool {
	id := pick
	if id == "" {
		look := st.data.Characters[cmp.Or(st.names[scenes.Base(who)], scenes.Base(who))].Look
		id = cmp.Or(look.Scene, look.Sprite)
	}
	if id == "" || strings.HasSuffix(id, "_horse") { // the horse alone
		return false
	}
	wide, ok := st.wide[id]
	if !ok {
		if s, err := sprite.Load(filepath.Join("../../assets/sprites", id+".spr")); err == nil {
			wide = s.Cell[0] >= 90
		}
		st.wide[id] = wide
	}
	return wide
}

// cover measures one person against the pieces drawn after them.
func (st *stage) cover(b *board, s stand, rider bool) cover {
	if lying[s.pose] {
		return cover{}
	}
	cu, cv := 2*s.at[0]+1, 2*s.at[1]+1 // small tiles
	lift := 0
	if u, v := int(math.Floor(cu)), int(math.Floor(cv)); b.Inside(u, v) {
		if h, ok := st.atlas.Catalog.Rules.Height(b.Step(u, v)); ok {
			lift = h.Lift
		}
	}
	foot := image.Pt(int(math.Round(16*(cu-cv))), int(math.Round(8*(cu+cv)))-lift)
	shift := image.Pt(0, headDown[s.pose])
	if rider {
		shift.Y = -riderUp
	}
	body, face := bodyBox, faceBox.Add(shift)
	if body.Min.Y += shift.Y; rider {
		body.Max.Y += shift.Y
	}
	area := body.Union(face).Add(foot)
	keys := []scenemap.Key{{Box: [4]float64{cu - .5, cv - .5, cu + .5, cv + .5}, Lift: lift, Rank: scenemap.RankPerson, X: float64(foot.X), Rect: area}}
	var near []scenemap.Piece
	for _, p := range b.pieces {
		if p.Lift >= lift && p.Rect.Overlaps(area) {
			near, keys = append(near, p), append(keys, p.Key)
		}
	}
	if len(near) == 0 {
		return cover{}
	}
	over := image.NewRGBA(area)
	share := func(img *image.RGBA, box image.Rectangle) float64 {
		n := 0
		for y := box.Min.Y; y < box.Max.Y; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				if img.RGBAAt(x, y).A > 128 {
					n++
				}
			}
		}
		return float64(n) / float64(box.Dx()*box.Dy())
	}
	out, most, after := cover{}, 0.0, false
	for _, i := range scenemap.Order(keys) {
		if i == 0 {
			after = true
			continue
		}
		p := near[i-1]
		if !after && p.Lift == lift { // higher ground is drawn later whatever its place
			continue
		}
		one := image.NewRGBA(area)
		for _, dst := range []*image.RGBA{over, one} {
			r := &renderer{a: st.atlas, dst: dst, flood: st.atlas.Catalog.Rules.Flood}
			for _, d := range p.Draws {
				r.draw(d)
			}
		}
		if s := share(one, area); s > most {
			out.by, most = p.Name, s
		}
	}
	out.body, out.face = share(over, body.Add(foot)), share(over, face.Add(foot))
	return out
}

// freeCells are the nearest whole cells who could stand on instead: open ground, nobody else there, nothing over them.
func (st *stage) freeCells(b *board, who string, at map[string]stand) [][2]float64 {
	const reach, most = 3, 4
	s := at[who]
	from, rider := s.at, st.rides(who, s.sprite)
	far := func(c [2]float64) float64 { return math.Hypot(c[0]-from[0], c[1]-from[1]) }
	var out [][2]float64
	for u := math.Round(from[0]) - reach; u <= math.Round(from[0])+reach; u++ {
		for v := math.Round(from[1]) - reach; v <= math.Round(from[1])+reach; v++ {
			c := [2]float64{u, v}
			taken := !b.foot.Open(int(2*u+1), int(2*v+1))
			for other, o := range at {
				taken = taken || other != who && math.Hypot(o.at[0]-u, o.at[1]-v) < 1
			}
			if s.at = c; !taken && st.cover(b, s, rider).body < .1 {
				out = append(out, c)
			}
		}
	}
	slices.SortStableFunc(out, func(x, y [2]float64) int { return cmp.Compare(far(x), far(y)) })
	return out[:min(most, len(out))]
}

// tileCell is the middle of a small tile in scene cells.
func tileCell(at [2]int) [2]float64 {
	return [2]float64{(float64(at[0]) - .5) / 2, (float64(at[1]) - .5) / 2}
}

// freeTiles are the nearest small tiles who could stand on instead: open ground, nobody else and no exit right beside
// it, nothing over them.
func (st *stage) freeTiles(b *board, a *content.ExploreArea, who string, rider bool) [][2]int {
	const reach, most = 8, 6
	p := a.People[who]
	var taken [][2]int
	for other, q := range a.People {
		if content.PersonName(other) != content.PersonName(who) || strings.Contains(who, "#") && other != who {
			taken = append(taken, q.At)
		}
	}
	for _, e := range a.Exits {
		taken = append(taken, e.At)
	}
	far := func(c [2]int) float64 { return math.Hypot(float64(c[0]-p.At[0]), float64(c[1]-p.At[1])) }
	var out [][2]int
	for u := p.At[0] - reach; u <= p.At[0]+reach; u++ {
		for v := p.At[1] - reach; v <= p.At[1]+reach; v++ {
			c := [2]int{u, v}
			if !b.foot.Open(u, v) || slices.ContainsFunc(taken, func(o [2]int) bool { return max(o[0]-u, u-o[0], o[1]-v, v-o[1]) < 2 }) {
				continue
			}
			if st.cover(b, stand{tileCell(c), p.Pose, p.Sprite}, rider).body < .1 {
				out = append(out, c)
			}
		}
	}
	slices.SortStableFunc(out, func(x, y [2]int) int { return cmp.Compare(far(x), far(y)) })
	return out[:min(most, len(out))]
}
