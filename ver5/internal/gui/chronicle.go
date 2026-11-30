package gui

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
	"srpg/internal/storage"
)

// The chronicle window (지난 이야기, docs/system-chronicle.md) shows the story as a graph down its left: a disc for
// each chapter start and battle with its title under it, joined by a cord, and where the story forks
// (content.Fork) the cord splits like ㅅ into one lane per arm, each labelled with what turns the story onto it,
// and joins again where the fork ends. Picking a disc lights it and fills the right side with what happens there,
// when it was last played and the officers' levels then, and 여기서 시작 plays on from that point.
const (
	chronicleW, chronicleH = 1120, 700
	chronNodeD             = 40  // the disc's diameter, UI px
	chronGlowD             = 72  // the light behind the chosen disc
	chronRowH              = 84  // from one disc to the next down a lane
	chronLaneGap           = 104 // between the lanes of a fork
	chronSplitH            = 156 // from a disc above a fork to the first discs of its lanes, room for the arms' labels
	chronJoinH             = 124 // from the last discs of a fork's lanes to the disc they join at
	chronOfficers          = 8   // the officers whose levels a point shows
)

// chronPanel is the graph's ground.
var chronPanel = color.NRGBA{R: 26, G: 17, B: 13, A: 255}

// chronNode is a disc of the graph: a waypoint on the arm its lane is (route empty off the forks), where it is in the
// graph's own space (x from the panel's left, y from its top) and its point when one is kept.
type chronNode struct {
	w     content.Waypoint
	route string
	arm   string // the arm's name on a fork
	at    image.Point
	entry *storage.ChronicleEntry
}

func (n chronNode) reached() bool { return n.entry != nil && !n.entry.Bad }

// chronCord is a straight length of cord in the graph's space, lit when the point it leads to was reached.
type chronCord struct {
	a, b image.Point
	lit  bool
}

// chronLabel is the words on a fork's branch: what turns the story onto that arm.
type chronLabel struct {
	text string
	at   image.Point // its centre top
	lit  bool
}

// chronicleView is the window's state: the graph as laid out when it opened, the disc chosen, the officers of its
// point and the graph's scroll.
type chronicleView struct {
	nodes  []chronNode
	cords  []chronCord
	rope   *ebiten.Image // the cords laid as dots, made the first time the graph is drawn
	labels []chronLabel
	height int
	sel    int // the chosen disc, -1 for none
	party  []core.Character
	list   scroller
	mapOff [2]float64 // where the map is drawn from in its panel, gliding toward the chosen point
	mapSet bool
	free   bool // debug: any disc starts a game set up as the waypoint window does (level, battle flags)
}

func chronicleKey(node, route string) string { return node + "@" + route }

func (g *Game) openChronicle() {
	points := map[string]storage.ChronicleEntry{}
	for _, e := range g.S.Chronicle() {
		points[chronicleKey(e.Node, e.Route)] = e
	}
	free := g.chron.free
	g.chron = layoutChronicle(g.S.Data, points, chronicleGraphW, free)
	v := &g.chron
	v.free = free
	var newest *storage.ChronicleEntry
	for i, n := range v.nodes {
		if n.reached() && (newest == nil || n.entry.At.After(newest.At)) {
			newest, v.sel = n.entry, i
		}
	}
	if v.sel >= 0 {
		v.list.top = max(0, v.nodes[v.sel].at.Y-chronicleGraphH/2)
	}
	g.pickChronicle(v.sel)
}

// chronicleGraphW×chronicleGraphH is the graph's panel, three tenths of the window.
const (
	chronicleGraphW = (chronicleW - 48) * 3 / 10
	chronicleGraphH = chronicleH - 96
)

// layoutChronicle lays the waypoints out as the graph, w px wide: one lane down the middle, split into one lane per
// arm over a fork's stretch. Only points kept are drawn (a recap once the story went past it), a fork only with the
// arms that have one; all draws every waypoint (the debug setup starts anywhere).
func layoutChronicle(d *content.Data, points map[string]storage.ChronicleEntry, w int, all bool) chronicleView {
	v := chronicleView{sel: -1}
	mid := w / 2
	ways := d.Waypoints()
	order := map[string]int{}
	for i, wp := range ways {
		order[wp.Node] = i
	}
	keep := func(i int, route string) bool {
		if all {
			return true
		}
		if !ways[i].Recap {
			e, ok := points[chronicleKey(ways[i].Node, route)]
			return ok && !e.Bad
		}
		for _, e := range points { // a recap: a later point on its lane, or anywhere after it off the forks
			if j, ok := order[e.Node]; ok && j > i && !e.Bad && (route == "" || e.Route == "" || e.Route == route) {
				return true
			}
		}
		return false
	}
	y := chronNodeD/2 + 8
	var last []int    // the discs the next one is joined to: the one above, or the last of every lane of a fork
	fromFork := false // last are the lanes of a fork
	add := func(wp content.Waypoint, route, arm string, at image.Point) int {
		n := chronNode{w: wp, route: route, arm: arm, at: at}
		if e, ok := points[chronicleKey(wp.Node, route)]; ok {
			n.entry = &e
		}
		v.nodes = append(v.nodes, n)
		return len(v.nodes) - 1
	}
	for i := 0; i < len(ways); {
		f := d.ForkAt(ways[i].Node)
		if f == nil {
			if keep(i, "") {
				n := add(ways[i], "", "", image.Pt(mid, y))
				for _, p := range last {
					v.join(p, n, fromFork)
				}
				last, fromFork = []int{n}, false
				y += chronRowH
			}
			i++
			continue
		}
		end := i
		for end < len(ways) && d.ForkAt(ways[end].Node) == f {
			end++
		}
		var arms []content.Arm
		for _, a := range f.Arms {
			if slices.ContainsFunc(ways[i:end], func(wp content.Waypoint) bool { return a.Shows(wp) && keep(order[wp.Node], a.ID) }) {
				arms = append(arms, a)
			}
		}
		if len(arms) == 0 {
			i = end
			continue
		}
		top := y - chronRowH + chronSplitH
		split := y - chronRowH + chronNodeD/2 + 34 // where the cord from the disc above splits
		rows := 0
		var lasts []int
		stemLit := false
		for k, a := range arms {
			x := mid + int((float64(k)-float64(len(arms)-1)/2)*chronLaneGap)
			prev := -1
			row := 0
			for _, wp := range ways[i:end] {
				if !a.Shows(wp) || !keep(order[wp.Node], a.ID) {
					continue
				}
				n := add(wp, a.ID, a.Name, image.Pt(x, top+row*chronRowH))
				if prev < 0 {
					bend := image.Pt(x, split+30)
					lit := v.nodes[n].reached()
					stemLit = stemLit || lit
					v.cords = append(v.cords, chronCord{image.Pt(mid, split), bend, lit}, chronCord{bend, v.nodes[n].at, lit})
					cond := a.Cond
					if cond == "" {
						cond = a.Name
					}
					v.labels = append(v.labels, chronLabel{cond, image.Pt(x, split+40), v.armReached(a.ID, f, d)})
				} else {
					v.join(prev, n, false)
				}
				prev = n
				row++
			}
			rows = max(rows, row)
			if prev >= 0 {
				lasts = append(lasts, prev)
			}
		}
		for _, p := range last {
			v.cords = append(v.cords, chronCord{v.nodes[p].at, image.Pt(mid, split), stemLit})
		}
		y = top + (rows-1)*chronRowH + chronJoinH
		last, fromFork = lasts, true
		i = end
	}
	v.height = y - chronRowH + chronNodeD/2 + 40
	return v
}

// join lays the cord from disc a down to disc b: straight when they share a lane, else down from a, across at a
// slant and down into b (a lane of a fork joining the middle again when fromFork).
func (v *chronicleView) join(a, b int, fromFork bool) {
	p, q := v.nodes[a].at, v.nodes[b].at
	lit := v.nodes[b].reached() && (!fromFork || v.nodes[a].reached())
	if p.X == q.X {
		v.cords = append(v.cords, chronCord{p, q, lit})
		return
	}
	// the lanes of a fork run down to the level of its longest, slant in and meet above the disc they join
	meet := image.Pt(q.X, q.Y-30)
	bend := image.Pt(p.X, meet.Y-30)
	if bend.Y < p.Y {
		bend.Y = p.Y
	}
	v.cords = append(v.cords, chronCord{p, bend, lit}, chronCord{bend, meet, lit}, chronCord{meet, q, lit})
}

// armReached reports whether a point of the arm of the fork is kept.
func (v *chronicleView) armReached(arm string, f *content.Fork, d *content.Data) bool {
	return slices.ContainsFunc(v.nodes, func(n chronNode) bool {
		return n.route == arm && n.reached() && d.ForkAt(n.w.Node) == f
	})
}

// pickChronicle chooses the i-th disc and reads the officers of its point.
func (g *Game) pickChronicle(i int) {
	v := &g.chron
	v.sel, v.party = i, nil
	if i < 0 || !v.nodes[i].reached() {
		return
	}
	n := v.nodes[i]
	state, err := g.S.Store.ChronicleLoad(n.w.Node, n.route)
	if err != nil {
		log.Printf("지난 이야기 %s: %v", n.w.Node, err)
		return
	}
	for _, c := range state.Characters {
		if !c.Temp && !c.Dead && len(v.party) < chronOfficers {
			v.party = append(v.party, c)
		}
	}
}

// chronicleTitle is a waypoint's name in the graph: its chronicle title, else where in the story it is.
func (g *Game) chronicleTitle(w content.Waypoint) string {
	if w.Title != "" {
		return w.Title
	}
	return g.chronicleWhere(w)
}

// chronicleWhere is where in the story a waypoint is: the chapter and its place, or the battle.
func (g *Game) chronicleWhere(w content.Waypoint) string {
	if w.Recap {
		return fmt.Sprintf("제 %d 장 뒤 · 막 사이 요약", w.Chapter)
	}
	if w.Stage != "" {
		return fmt.Sprintf("제 %d 장 · %s", w.Chapter, g.S.Data.Stages[g.S.Data.StageIndex(w.Stage)].Name)
	}
	if w.Place != "" {
		return fmt.Sprintf("제 %d 장 · %s", w.Chapter, w.Place)
	}
	return fmt.Sprintf("제 %d 장", w.Chapter)
}

func (g *Game) chronicleWindow(dst *ebiten.Image, x, y, w, h int) {
	v := &g.chron
	view := image.Rect(x+24, y+72, x+24+chronicleGraphW, y+72+chronicleGraphH)
	rect(dst, float32(view.Min.X), float32(view.Min.Y), float32(view.Dx()), float32(view.Dy()), chronPanel)
	g.chronicleGraph(dst, view)
	strokeRect(dst, float32(view.Min.X)+.5, float32(view.Min.Y)+.5, float32(view.Dx())-1, float32(view.Dy())-1, 1, goldDim)
	if g.Debug {
		box := image.Rect(x+w-300, y+34, x+w-32, y+64)
		g.addButton(box, "설정하고 시작", func() { v.free = !v.free; g.openChronicle() })
		strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+7.5, 15, 15, 1, goldDim)
		if v.free {
			rect(dst, float32(box.Min.X+3), float32(box.Min.Y+10), 10, 10, gold)
		}
		g.label(dst, "디버그 · 레벨과 전투 결과를 정해 시작", float64(box.Min.X+24), float64(box.Min.Y+5), 14, muted)
	}
	if v.free && v.sel >= 0 { // the waypoint window's setup, for whichever disc is chosen, reached or not
		n := v.nodes[v.sel]
		r := image.Rect(view.Max.X+32, y+72, x+w-32, y+h-8)
		g.label(dst, g.chronicleTitle(n.w), float64(r.Min.X), float64(r.Min.Y+4), 26, gold)
		g.label(dst, g.chronicleWhere(n.w), float64(r.Min.X), float64(r.Min.Y+44), 15, muted)
		g.waypointSetup(dst, image.Rect(r.Min.X, r.Min.Y+80, r.Max.X, r.Max.Y))
		g.overlayActs = append(g.overlayActs, action{"여기서 시작", true, func() { g.pickWaypoint(n.w.Node) }})
		return
	}
	if v.sel >= 0 {
		g.chronicleMap(dst, image.Rect(view.Max.X+12, view.Min.Y, x+w-16, view.Max.Y), v.nodes[v.sel].w.At)
	}
	g.chronicleDetail(dst, image.Rect(view.Max.X+32, y+72, x+w-32, y+h-8))
	if v.sel >= 0 && v.nodes[v.sel].w.Recap && g.chronicleSeen(v.sel) {
		node := v.nodes[v.sel].w.Node
		g.overlayActs = append(g.overlayActs, action{"다시 보기", !v.nodes[v.sel].reached(), func() { g.playRecap(node) }})
	}
	if v.sel >= 0 && v.nodes[v.sel].reached() {
		n := v.nodes[v.sel]
		g.overlayActs = append(g.overlayActs, action{"여기서 시작", true, func() {
			g.request(session.Request{Op: "chronicle_load", Node: n.w.Node, Route: n.route})
		}})
	}
}

// chronicleSeen reports whether the story went past the i-th disc: it, or a later disc on its lane or after the
// lanes join, was reached. A recap between acts can be watched again then, even from a game that passed it before
// recaps were kept.
func (g *Game) chronicleSeen(i int) bool {
	v := &g.chron
	for j := i; j < len(v.nodes); j++ {
		if n := v.nodes[j]; n.reached() && (n.route == "" || n.route == v.nodes[i].route) {
			return true
		}
	}
	return false
}

// chronicleGraph draws the graph in view, scrolled.
func (g *Game) chronicleGraph(dst *ebiten.Image, view image.Rectangle) {
	v := &g.chron
	l := &v.list
	clip := l.begin(dst, view, v.height)
	off := func(p image.Point) (float64, float64) {
		return float64(view.Min.X + p.X), float64(view.Min.Y + p.Y - l.top)
	}
	a := g.assets
	if v.rope == nil {
		v.rope = ebiten.NewImageFromImage(chronicleRope(v.cords, chronicleGraphW, v.height, a.chronicleArt("rope"), a.chronicleArt("rope_dim")))
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(chronDot, chronDot)
	op.GeoM.Translate(float64(view.Min.X), float64(view.Min.Y-l.top))
	drawScaled(clip, v.rope, op)
	for _, lb := range v.labels {
		x, y := off(lb.at)
		fg := muted
		if lb.lit {
			fg = gold
		}
		g.chronicleCaption(clip, lb.text, x, y, 12, fg, chronLaneGap-8, true)
	}
	for i, n := range v.nodes {
		x, y := off(n.at)
		if y < float64(view.Min.Y)-chronRowH || y > float64(view.Max.Y)+chronRowH {
			continue
		}
		hit := image.Rect(int(x)-chronLaneGap/2+2, int(y)-chronNodeD/2-4, int(x)+chronLaneGap/2-2, int(y)+chronNodeD/2+34)
		i := i
		l.row(i, hit, view, func() { g.pickChronicle(i) })
		if i == v.sel {
			pulse := .78 + .22*math.Sin(float64(g.ticks)/24)
			drawDisc(clip, a.chronicleArt("glow"), x, y, chronGlowD, float32(pulse))
		} else if hovered(hit.Intersect(view)) {
			drawDisc(clip, a.chronicleArt("glow"), x, y, chronNodeD+16, .45)
		}
		img := a.chronicleArt("node_empty")
		switch {
		case n.reached() && n.w.Stage != "":
			img = a.chronicleArt("node")
		case n.reached():
			img = a.chronicleArt("node_story")
		}
		drawDisc(clip, img, x, y, chronNodeD, 1)
		fg := muted
		switch {
		case i == v.sel:
			fg = gold
		case n.reached():
			fg = ink
		}
		g.chronicleCaption(clip, g.chronicleTitle(n.w), x, y+chronNodeD/2+5, 13, fg, chronLaneGap-6, false)
	}
	l.drawBar(dst, view, v.height)
}

// chronicleCaption draws s centred on x from y down, broken into lines no wider than w, on a plate of the panel's
// colour so a cord passing behind it does not cross the words; framed is the plate of a fork's label.
func (g *Game) chronicleCaption(dst *ebiten.Image, s string, x, y, size float64, c color.Color, w int, framed bool) {
	lines := strings.Split(wrapWidth(s, g.face(size), float64(w)), "\n")
	lw := 0.0
	for _, l := range lines {
		lw = max(lw, g.width(l, size))
	}
	px, pw, ph := float32(x-lw/2-5), float32(lw+10), float32(float64(len(lines))*size*1.3+5)
	rect(dst, px, float32(y-1), pw, ph, chronPanel)
	if framed {
		strokeRect(dst, px+.5, float32(y-1)+.5, pw-1, ph-1, 1, goldDim)
	}
	for i, line := range lines {
		g.centered(dst, line, x, y+float64(i)*size*1.3+size*.7, size, c)
	}
}

// chronicleDetail draws what the chosen point is in r: its title, where it is, what happens, when it was last
// played and the officers' levels then.
func (g *Game) chronicleDetail(dst *ebiten.Image, r image.Rectangle) {
	v := &g.chron
	left := float64(r.Min.X)
	if v.sel < 0 {
		g.label(dst, "아직 기록된 곳이 없습니다.", left, float64(r.Min.Y+20), 18, ink)
		g.label(dst, "새 장이나 전투에 닿으면 왼쪽 그래프에 불이 켜집니다.", left, float64(r.Min.Y+52), 15, muted)
		return
	}
	n := v.nodes[v.sel]
	y := float64(r.Min.Y + 4)
	g.label(dst, g.chronicleTitle(n.w), left, y, 28, gold)
	y += 48
	where := g.chronicleWhere(n.w)
	if n.arm != "" {
		where += "   ·   갈래: " + n.arm
	}
	g.label(dst, where, left, y, 15, muted)
	y += 30
	rect(dst, float32(left), float32(y), float32(r.Dx()), 1, goldDim)
	y += 18
	if n.w.Recap && !n.reached() && g.chronicleSeen(v.sel) { // passed before recaps were kept: only watched
		g.label(dst, wrapWidth(n.w.Summary, g.face(17), float64(r.Dx()-48)), left, y, 17, ink)
		return
	}
	if !n.reached() {
		msg := "아직 가 보지 않은 곳입니다."
		if n.entry != nil {
			msg = "이 기록은 읽을 수 없습니다."
		} else if n.route != "" {
			msg += " 이 갈래로 오려면 갈림길 앞의 기록에서 다시 시작해 보세요."
		}
		g.label(dst, wrapWidth(msg, g.face(17), float64(r.Dx()-48)), left, y, 17, muted)
		return
	}
	if n.w.Summary != "" {
		s := wrapWidth(n.w.Summary, g.face(17), float64(r.Dx()-48))
		g.label(dst, s, left, y, 17, ink)
		y += float64(len(strings.Split(s, "\n")))*17*1.45 + 22
	}
	rect(dst, float32(left), float32(y), float32(r.Dx()), 1, goldDim)
	y += 16
	g.label(dst, "마지막 플레이", left, y, 15, muted)
	g.label(dst, n.entry.At.Format("2006년 1월 2일 15:04"), left+120, y, 15, ink)
	y += 34
	g.label(dst, "주요 장수", left, y, 15, muted)
	y += 28
	const cell, size = 84, 56
	for i, c := range v.party {
		cx := left + float64(i%8)*cell
		cy := y + float64(i/8)*(size+44)
		g.portrait(dst, c.Def, "", cx+(cell-size)/2-4, cy, size)
		name := g.S.Data.Characters[c.Def].Name
		g.centered(dst, name, cx+cell/2-4, cy+size+12, 13, ink)
		g.centered(dst, fmt.Sprintf("Lv %d", c.Level), cx+cell/2-4, cy+size+30, 13, gold)
	}
	g.label(dst, "지금 진행과 저장은 그대로 남습니다.", left, float64(r.Max.Y-8), 13, muted)
}

// chronMapBounds is the stretch of land the chronicle's map shows (graphics/ui/chronicle/map.json, written with the
// map by tools/ui/chronicle_map_drafts.py --bake): mercator between those longitudes and latitudes.
type chronMapBounds struct{ Lon0, Lon1, Lat0, Lat1 float64 }

// chronMapZoom is how much larger than its panel the map is drawn, so it can be moved to bring the point into view;
// chronMapSpot is where in the panel (fractions of it) the point is brought, the empty space under the words.
const chronMapZoom = 1.6

var chronMapSpot = [2]float64{.70, .80}

// chronicleMap draws the ink map of the Han lands faintly over r, behind the point's words, moved so that where
// the point happened sits in the panel's empty lower right (gliding there when another point is chosen), and there
// rings spreading out like a stone dropped in water.
func (g *Game) chronicleMap(dst *ebiten.Image, r image.Rectangle, at [2]float64) {
	a, v := g.assets, &g.chron
	img := a.chronicleArt("map")
	b := a.chronicleMapBounds()
	if img == nil || b.Lon1 == b.Lon0 {
		return
	}
	w, h := float64(r.Dx())*chronMapZoom, float64(r.Dy())*chronMapZoom
	merc := func(lat float64) float64 { return math.Log(math.Tan(math.Pi/4 + lat*math.Pi/360)) }
	u := (at[0] - b.Lon0) / (b.Lon1 - b.Lon0)
	t := (merc(b.Lat1) - merc(at[1])) / (merc(b.Lat1) - merc(b.Lat0))
	if at != [2]float64{} {
		want := [2]float64{chronMapSpot[0]*float64(r.Dx()) - u*w, chronMapSpot[1]*float64(r.Dy()) - t*h}
		if !v.mapSet {
			v.mapOff, v.mapSet = want, true
		}
		v.mapOff[0] += (want[0] - v.mapOff[0]) * .12
		v.mapOff[1] += (want[1] - v.mapOff[1]) * .12
	}
	clip := clipTo(dst, r)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(w/float64(img.Bounds().Dx()), h/float64(img.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X)+v.mapOff[0], float64(r.Min.Y)+v.mapOff[1])
	drawScaled(clip, img, op)
	if at == [2]float64{} {
		return
	}
	x, y := float64(r.Min.X)+v.mapOff[0]+u*w, float64(r.Min.Y)+v.mapOff[1]+t*h
	ring := color.NRGBA{R: 240, G: 200, B: 120, A: 255}
	const period, rings = 180, 3
	for k := range rings {
		t := float64((g.ticks+k*period/rings)%period) / period
		alpha := .6 * math.Pow(1-t, 1.6) * math.Min(1, t*8)
		circle(clip, x, y, 3+t*30, 1.6, withAlpha(ring, alpha))
	}
	pulse := .7 + .3*math.Sin(float64(g.ticks)/30)
	dot(clip, x, y, 2.6, withAlpha(ring, pulse))
}

// chronicleMapBounds reads graphics/ui/chronicle/map.json once; zero when it is missing.
func (a *Assets) chronicleMapBounds() chronMapBounds {
	if a.chronicleBounds == nil {
		a.chronicleBounds = &chronMapBounds{}
		if b, err := os.ReadFile(filepath.Join(a.dir, "ui", "chronicle", "map.json")); err == nil {
			if err = json.Unmarshal(b, a.chronicleBounds); err != nil {
				log.Printf("chronicle map: %v", err)
			}
		}
	}
	return *a.chronicleBounds
}

func withAlpha(c color.NRGBA, a float64) color.NRGBA {
	c.A = uint8(math.Max(0, math.Min(1, a)) * 255)
	return c
}

// circle strokes a circle of radius r UI px round (x, y), width px thick.
func circle(dst *ebiten.Image, x, y, r, width float64, c color.Color) {
	s := drawPx
	vector.StrokeCircle(dst, float32(x*s+drawOX), float32(y*s+drawOY), float32(r*s), float32(width*s), c, true)
}

// dot fills a circle of radius r UI px round (x, y).
func dot(dst *ebiten.Image, x, y, r float64, c color.Color) {
	s := drawPx
	vector.FillCircle(dst, float32(x*s+drawOX), float32(y*s+drawOY), float32(r*s), c, true)
}

// chronDot is how many UI px a dot of the graph's pictures is across.
const chronDot = 2

// chronicleRope lays the cords as dots, chronDot UI px each, on a picture of a graph w×h UI px: a cord three dots
// thick in the twisted colours of its rope picture (rope where lit, dim where not; lit wins where they cross), and
// round it an edge a dot wide, light on its left and top, dark on its right and bottom.
func chronicleRope(cords []chronCord, w, h int, rope, dim *ebiten.Image) *image.RGBA {
	dw, dh := w/chronDot+2, h/chronDot+2
	state := make([]uint8, dw*dh) // 0 none, 1 lit, 2 dim
	at := func(x, y int) uint8 {
		if x < 0 || y < 0 || x >= dw || y >= dh {
			return 0
		}
		return state[y*dw+x]
	}
	for _, c := range cords {
		ax, ay, bx, by := c.a.X/chronDot, c.a.Y/chronDot, c.b.X/chronDot, c.b.Y/chronDot
		steps := max(abs(bx-ax), abs(by-ay))
		steep := abs(by-ay) >= abs(bx-ax)
		for i := 0; i <= steps; i++ {
			x := ax + int(math.Round(float64((bx-ax)*i)/float64(max(1, steps))))
			y := ay + int(math.Round(float64((by-ay)*i)/float64(max(1, steps))))
			for j := -1; j <= 1; j++ {
				px, py := x+j, y
				if !steep {
					px, py = x, y+j
				}
				if px < 0 || py < 0 || px >= dw || py >= dh {
					continue
				}
				if k := py*dw + px; c.lit {
					state[k] = 1
				} else if state[k] == 0 {
					state[k] = 2
				}
			}
		}
	}
	tiles := [3]*ebiten.Image{nil, rope, dim}
	pick := func(s uint8, x, y int) color.Color {
		t := tiles[s]
		if t == nil {
			return color.NRGBA{}
		}
		return t.At(x, y)
	}
	out := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range dh {
		for x := range dw {
			if s := at(x, y); s != 0 {
				out.Set(x, y, pick(s, 1+(x+y)%3, 0))
				continue
			}
			switch {
			case at(x+1, y) != 0:
				out.Set(x, y, pick(at(x+1, y), 0, 0))
			case at(x, y+1) != 0:
				out.Set(x, y, pick(at(x, y+1), 0, 0))
			case at(x-1, y) != 0:
				out.Set(x, y, pick(at(x-1, y), 4, 0))
			case at(x, y-1) != 0:
				out.Set(x, y, pick(at(x, y-1), 4, 0))
			}
		}
	}
	return out
}

// drawDisc draws the dot picture img d UI px across centred on (x, y), alpha its opacity.
func drawDisc(dst, img *ebiten.Image, x, y, d float64, alpha float32) {
	if img == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(d/float64(img.Bounds().Dx()), d/float64(img.Bounds().Dy()))
	op.GeoM.Translate(x-d/2, y-d/2)
	op.ColorScale.ScaleAlpha(alpha)
	drawScaled(dst, img, op)
}

// chronicleArt is a dot picture of the chronicle graph (graphics/ui/chronicle/<name>.png, tools/ui/chronicle_art.py),
// read the first time it is drawn; nil when it is missing.
func (a *Assets) chronicleArt(name string) *ebiten.Image {
	if im, ok := a.chronicle[name]; ok {
		return im
	}
	if a.chronicle == nil {
		a.chronicle = map[string]*ebiten.Image{}
	}
	var im *ebiten.Image
	if pix, err := loadRGBA(filepath.Join(a.dir, "ui", "chronicle", name+".png")); err == nil {
		im = ebiten.NewImageFromImage(pix)
	} else if !os.IsNotExist(err) {
		log.Printf("chronicle %s: %v", name, err)
	}
	a.chronicle[name] = im
	return im
}

// updateChronicle scrolls the graph by the wheel or a drag and picks the disc a press is let go on without dragging.
func (g *Game) updateChronicle() bool {
	if g.overlay() != "chronicle" {
		g.chron.list.pressed = false
		return false
	}
	x, y := cursorPos()
	if g.chron.free && g.waypoints.flags.update(image.Pt(x, y)) { // the setup's battle flags
		return true
	}
	return g.chron.list.update(image.Pt(x, y))
}
