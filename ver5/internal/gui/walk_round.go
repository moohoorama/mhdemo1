package gui

import (
	"container/heap"
	"math"
	"slices"

	"srpg/internal/scenes"
)

// People walking to the places an event puts them at (adoptScene) go round whoever stands on the stage, round the
// map's trees and houses, and round each other. A Move of a scene goes the way it is written, and round people only
// when that way leads through somebody (roundPeople).

const (
	bodyRoom  = .5 // cells between two people's feet below which one walks through the other
	closeRoom = .7 // below this one brushes past the other
	closeCost = 2. // what each half cell of that costs a walk, in cells
	easeRoom  = 1. // cells a walk keeps from people where that is no great way round
	easeCost  = .5
	turnCost  = .5 // what a turn costs
	roundStep = .5 // cells from one point of a planned walk to the next
)

// placeWalk is one person's walk from where they stand to a place.
type placeWalk struct {
	key      string
	from, to [2]float64
	path     [][2]float64
}

// at is where the walker is after walking dist cells: at their place once the way is done.
func (w *placeWalk) at(dist float64) [2]float64 {
	p := w.from
	for _, q := range w.path {
		d := math.Hypot(q[0]-p[0], q[1]-p[1])
		if dist < d {
			return [2]float64{p[0] + (q[0]-p[0])*dist/d, p[1] + (q[1]-p[1])*dist/d}
		}
		dist -= d
		p = q
	}
	return p
}

// planWalks finds a way for each of walks, in order, round the people standing, the walks planned before it and the
// places those planned after it set out from. All set off together and keep one pace. A walk nobody leaves room for
// goes past people, and one with no open ground to its place straight there.
func (gr *exitGround) planWalks(walks []*placeWalk, standing [][2]float64) {
	for i, w := range walks {
		waiting := slices.Clone(standing)
		for _, o := range walks[i+1:] {
			waiting = append(waiting, o.from)
		}
		w.path = gr.wayRound(w, waiting, walks[:i])
		if w.path == nil {
			w.path = gr.wayRound(w, standing, walks[:i])
		}
		if w.path == nil {
			w.path = gr.wayRound(w, nil, nil)
		}
		if w.path == nil {
			w.path = scenePath(w.from[0], w.from[1], w.to[0], w.to[1])
		}
	}
}

// through tells whether the walk comes closer to somebody at o than bodyRoom on its way, and than it starts and ends.
func (w *placeWalk) through(o [2]float64) bool {
	apart := func(p [2]float64) float64 { return math.Hypot(p[0]-o[0], p[1]-o[1]) }
	room, p := min(bodyRoom, apart(w.from), apart(w.to))-.01, w.from
	for _, q := range w.path {
		for i, n := 1, int(math.Ceil(math.Hypot(q[0]-p[0], q[1]-p[1])*10)); i <= n; i++ {
			k := float64(i) / float64(n)
			if apart([2]float64{p[0] + (q[0]-p[0])*k, p[1] + (q[1]-p[1])*k}) < room {
				return true
			}
		}
		p = q
	}
	return false
}

// roundPeople is the way to the end of path from from that goes round those standing, when path leads through one of
// them; nil when it leads through nobody or there is no way round. The half-cell grid lies on the walk's end, so a
// narrow way may show only from the other: the shorter of the two is taken.
func (gr *exitGround) roundPeople(from [2]float64, path, standing [][2]float64) [][2]float64 {
	if len(path) == 0 {
		return nil
	}
	w := &placeWalk{from: from, to: path[len(path)-1], path: path}
	if !slices.ContainsFunc(standing, w.through) {
		return nil
	}
	cells := func(path [][2]float64) (n float64) {
		for i := 1; i < len(path); i++ {
			n += math.Abs(path[i][0]-path[i-1][0]) + math.Abs(path[i][1]-path[i-1][1])
		}
		return n
	}
	way := gr.wayRound(w, standing, nil)
	back := gr.wayRound(&placeWalk{from: w.to, to: from}, standing, nil)
	if back != nil {
		back = append([][2]float64{w.to}, back...)
		slices.Reverse(back)
	}
	if back != nil && (way == nil || cells(back) < cells(append([][2]float64{from}, way...))-.5) {
		return back[1:]
	}
	return way
}

// endFacing is the way somebody faces who has walked path from from.
func endFacing(from [2]float64, path [][2]float64) string {
	p := append([][2]float64{from}, path...)
	n := len(p)
	return facing(p[n-1][0]-p[n-2][0], p[n-1][1]-p[n-2][1])
}

// standing is where everybody but key stands who stays there while the beats now playing go on.
func (s *scene) standing(key string) [][2]float64 {
	var out [][2]float64
	for k, o := range s.actors {
		if k == key || o.gone || o.leave != nil || o.walk != nil || len(s.paths[k]) > 0 || s.patrol[k] != nil {
			continue
		}
		if s.gi < len(s.groups) && slices.ContainsFunc(s.groups[s.gi], func(st scenes.Step) bool { return st.Actor == k && len(st.Move) == 2 }) {
			continue
		}
		out = append(out, [2]float64{o.u, o.v})
	}
	return out
}

// roundNode is a point of the half-cell grid laid out from a walk's place, and the way it was come to (an index
// into smallSteps, -1 at the start).
type roundNode struct{ i, j, dir int }

type roundItem struct {
	n    roundNode
	f    float64 // cost so far and the least that is left
	dist float64 // cells walked
}

type roundQueue []roundItem

func (q roundQueue) Len() int           { return len(q) }
func (q roundQueue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q roundQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *roundQueue) Push(x any)        { *q = append(*q, x.(roundItem)) }
func (q *roundQueue) Pop() any {
	old := *q
	n := old[len(old)-1]
	*q = old[:len(old)-1]
	return n
}

// wayRound is the cheapest way (A*) from w.from to w.to in half-cell steps along u and v over open ground, clear of
// those standing and of the walks others are on by the time it gets there; nil when there is none.
func (gr *exitGround) wayRound(w *placeWalk, standing [][2]float64, others []*placeWalk) [][2]float64 {
	at := func(n roundNode) [2]float64 {
		return [2]float64{w.to[0] + float64(n.i)*roundStep, w.to[1] + float64(n.j)*roundStep}
	}
	apart := func(p, q [2]float64) float64 { return math.Hypot(p[0]-q[0], p[1]-q[1]) }
	// crowd is what being at p after dist cells costs for the people about, and whether there is room at all.
	// Somebody the walk starts or ends closer to than bodyRoom may be come as near as that.
	crowd := func(p [2]float64, dist float64) (float64, bool) {
		cost := 0.0
		near := func(o [2]float64) bool {
			d := apart(p, o)
			switch {
			case d < closeRoom:
				cost += closeCost
			case d < easeRoom-1e-9:
				cost += easeCost
			}
			return d < min(bodyRoom, apart(w.from, o), apart(w.to, o))-1e-9
		}
		if slices.ContainsFunc(standing, near) {
			return 0, false
		}
		for _, o := range others {
			if near(o.at(dist)) {
				return 0, false
			}
		}
		return cost, true
	}
	left := func(p [2]float64) float64 { return math.Abs(p[0]-w.to[0]) + math.Abs(p[1]-w.to[1]) }
	home := smallTileAt(w.from[0], w.from[1])
	lo := [2]float64{min(0, w.from[0], w.to[0]) - roundStep, min(0, w.from[1], w.to[1]) - roundStep}
	hi := [2]float64{max(float64(gr.w-1), w.from[0], w.to[0]) + roundStep, max(float64(gr.h-1), w.from[1], w.to[1]) + roundStep}
	step := func(p, q [2]float64) bool {
		return gr.stepOpen(p, q, home) || q == w.to && !gr.cliffAhead(p, q) // a seat is no open ground
	}

	cost, prev := map[roundNode]float64{}, map[roundNode]roundNode{}
	q := &roundQueue{}
	// from the start onto the grid: the points of the four corners around it
	base := roundNode{int(math.Floor((w.from[0] - w.to[0]) / roundStep)), int(math.Floor((w.from[1] - w.to[1]) / roundStep)), -1}
	for _, c := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		n := roundNode{base.i + c[0], base.j + c[1], -1}
		p := at(n)
		if d := math.Abs(p[0]-w.from[0]) + math.Abs(p[1]-w.from[1]); d < roundStep*2 && step(w.from, p) {
			cost[n] = d
			heap.Push(q, roundItem{n, d + left(p), d})
		}
	}
	for q.Len() > 0 {
		cur := heap.Pop(q).(roundItem)
		if cur.n.i == 0 && cur.n.j == 0 {
			var grid [][2]float64
			for n, more := cur.n, true; more; n, more = prev[n] {
				grid = append(grid, at(n))
			}
			slices.Reverse(grid)
			own := &placeWalk{from: w.from, path: walkThrough(w.from, straighten(w.from, grid))}
			clear := true
			for d, p := 0.0, w.from; clear && p != w.to; {
				d += roundStep / 2
				q := own.at(d)
				_, clear = crowd(q, d)
				clear = clear && step(p, q)
				p = q
			}
			if clear {
				return own.path
			}
			return walkThrough(w.from, grid)
		}
		if cur.f > cost[cur.n]+left(at(cur.n))+1e-9 {
			continue
		}
		for d, s := range smallSteps {
			n := roundNode{cur.n.i + s[0], cur.n.j + s[1], d}
			p := at(n)
			if p[0] < lo[0] || p[1] < lo[1] || p[0] > hi[0] || p[1] > hi[1] || !step(at(cur.n), p) {
				continue
			}
			dist := cur.dist + roundStep
			extra, room := crowd(p, dist)
			if !room {
				continue
			}
			c := cost[cur.n] + roundStep + extra
			if cur.n.dir >= 0 && cur.n.dir != d {
				c += turnCost
			}
			if old, seen := cost[n]; !seen || c < old-1e-9 {
				cost[n], prev[n] = c, cur.n
				heap.Push(q, roundItem{n, c + left(p), dist})
			}
		}
	}
	return nil
}

// straighten takes a way over the grid from from, which lies off it, onto from's own line: the first leg runs along
// that rather than stepping onto the grid's first.
func straighten(from [2]float64, grid [][2]float64) [][2]float64 {
	var out [][2]float64
	p := from
	for i := 1; i < len(grid); i++ {
		axis := 0
		if grid[i][0] == grid[i-1][0] {
			axis = 1
		}
		p[axis] = grid[i][axis]
		out = append(out, p)
	}
	return append(out, grid[len(grid)-1])
}

// walkThrough is the walk from p through points, a cell a step along each straight leg.
func walkThrough(p [2]float64, points [][2]float64) [][2]float64 {
	var path [][2]float64
	for i, q := range points {
		if i+1 < len(points) { // no stop in the middle of a leg
			r := points[i+1]
			if p[0] == q[0] && q[0] == r[0] && (q[1]-p[1])*(r[1]-q[1]) >= 0 || p[1] == q[1] && q[1] == r[1] && (q[0]-p[0])*(r[0]-q[0]) >= 0 {
				continue
			}
		}
		path = append(path, scenePath(p[0], p[1], q[0], q[1])...)
		p = q
	}
	return path
}
