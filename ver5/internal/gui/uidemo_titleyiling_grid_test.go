package gui

import (
	"container/heap"
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// Offline cooperative A*. A layer spans six ticks. Reserve the swept foot
// ellipse as well as the endpoints, including across the loop boundary.
type footCell struct{ x, y int }

func cellAt(x, y float64) footCell     { return footCell{int(math.Round(x / 6)), int(math.Round(y / 4))} }
func (c footCell) point() yilingPoint  { return yilingPoint{float64(6 * c.x), float64(4 * c.y)} }
func (c footCell) dist(b footCell) int { dx, dy := c.x-b.x, c.y-b.y; return dx*dx + dy*dy }

type footEdge struct{ a, b footCell }
type footGrid struct {
	layers  [yilingFrames / 6][]footEdge
	blocked map[footCell]bool
}

func (g *footGrid) clear(a, b footCell, t int) bool {
	if g.blocked[b] {
		return false
	}
	for _, e := range g.layers[t%len(g.layers)] {
		if b.dist(e.b) > 100 {
			continue
		}
		x, y := a.x-e.a.x, a.y-e.a.y
		dx, dy := b.x-e.b.x-x, b.y-e.b.y-y
		v := dx*dx + dy*dy
		dot := -(dx*x + dy*y)
		if b.dist(e.b) < 9 || a.dist(e.a) < 9 || (dot > 0 && dot < v && (x*x+y*y-9)*v < dot*dot) {
			return false
		}
	}
	return true
}

type footState struct {
	footCell
	step int
}
type footNode struct {
	footState
	cost, score int
	prev        *footNode
}
type footQueue []*footNode

func (q footQueue) Len() int           { return len(q) }
func (q footQueue) Less(i, j int) bool { return q[i].score < q[j].score }
func (q footQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *footQueue) Push(a any)        { *q = append(*q, a.(*footNode)) }
func (q *footQueue) Pop() any          { last := len(*q) - 1; n := (*q)[last]; *q = (*q)[:last]; return n }

func (g *footGrid) route(start footCell, guide []footCell, begin, hold int) []footCell {
	end := len(guide) - 1
	goal := guide[end]
	queue := footQueue{&footNode{footState: footState{start, 0}}}
	costs := map[footState]int{}
	free := map[footCell]bool{}
	for queue.Len() > 0 {
		cur := heap.Pop(&queue).(*footNode)
		if cur.cost > costs[cur.footState] {
			continue
		}
		if cur.step == end {
			path := make([]footCell, len(guide))
			for n := cur; n != nil; n = n.prev {
				path[n.step] = n.footCell
			}
			return path
		}
		step := cur.step + 1
		for dx := -3; dx <= 3; dx++ {
			for dy := -4; dy <= 4; dy++ {
				// Bound progress even when the straight guide cuts through a tent.
				limit := 52
				if cur.x < 70 && cur.y < 52 {
					limit = 40
				}
				if dx*dx*9+dy*dy*4 > limit {
					continue
				}
				c := footCell{cur.x + dx, cur.y + dy}
				dev := c.dist(guide[step])
				if dev > 18*18 {
					continue
				}
				cost := cur.cost + dev + dx*dx + dy*dy
				if cur.prev != nil {
					turnX, turnY := dx-cur.x+cur.prev.x, dy-cur.y+cur.prev.y
					cost += 3 * (turnX*turnX + turnY*turnY)
				}
				key := footState{c, step}
				if old, ok := costs[key]; ok && cost >= old {
					continue
				}
				if !g.clear(cur.footCell, c, begin+cur.step) {
					continue
				}
				if step == end {
					if _, ok := free[c]; !ok {
						free[c] = true
						for t := begin + end; t < hold; t++ {
							if !g.clear(c, c, t) {
								free[c] = false
								break
							}
						}
					}
					if !free[c] {
						continue
					}
					cost += dev * 18
				}
				costs[key] = cost
				// Weighted time-to-go plus a penalty for falling off the route.
				h := 48*(end-step) + dev*4
				if step == end {
					h = 0
				}
				if d := c.dist(goal); d > 16*(end-step)*(end-step) {
					h += d
				}
				heap.Push(&queue, &footNode{key, cost, cost + h, cur})
			}
		}
	}
	return nil
}

func TestBuildYilingTracks(t *testing.T) {
	if os.Getenv("YILING_BUILD") != "1" {
		t.Skip("offline path export")
	}
	const dir = "../../assets/graphics/title/yiling/"
	data, err := os.ReadFile(dir + "shot.json")
	require.NoError(t, err)
	var s struct {
		yilingShot
		Walls [][2]yilingPoint
	}
	require.NoError(t, json.Unmarshal(data, &s))
	s.companies()
	g := footGrid{blocked: map[footCell]bool{}}
	obstacles := [][3]int{{115, 234, 22}, {164, 538, 24}, {296, 473, 20}, {348, 501, 20}, {426, 100, 21}, {911, 537, 21}, {1012, 733, 19}, {46, 597, 18}, {606, 424, 44}, {580, 230, 13}, {782, 352, 13}, {1050, 506, 13}, {421, 494, 13}}
	for _, p := range s.Tents {
		obstacles = append(obstacles, [3]int{p[0], p[1], 31})
	}
	for x := -30; x < 250; x++ {
		for y := -40; y < 245; y++ {
			c := footCell{x, y}
			for _, p := range obstacles {
				dx, dy := x*6-p[0], y*4-p[1]
				if 4*dx*dx+9*dy*dy < 4*p[2]*p[2] {
					g.blocked[c] = true
				}
			}
			for _, wall := range s.Walls {
				a, b := wall[0], wall[1]
				px, py := float64(x*6), float64(y*4)
				u := min(1., max(0., (px-a[0])/(b[0]-a[0])))
				if math.Hypot(px-a[0]-u*(b[0]-a[0]), py-a[1]-u*(b[1]-a[1])) < 12 {
					g.blocked[c] = true
				}
			}
		}
	}
	// If a later soldier gets boxed in, reserve its escape before the others.
	var tracks map[string][][]yilingPoint
retry:
	for attempt := 0; ; attempt++ {
		clear(g.layers[:])
		tracks = map[string][][]yilingPoint{}
		for i := range s.Troops {
			p := &s.Troops[i]
			var paths [][]footCell
			var start footCell
			for j, l := range p.Legs {
				begin, end := l.steps()
				hold := end
				if j+1 < len(p.Legs) {
					hold, _ = p.Legs[j+1].steps()
				}
				line := s.Paths[l.Path]
				goal := contactCell(p, l, line[len(line)-1])
				origin := start.point()
				if j == 0 {
					origin = yilingPoint{line[0][0] + l.From[0], line[0][1] + l.From[1]}
				}
				guide := make([]footCell, end-begin+1)
				for k := range guide {
					q := float64(k) / float64(end-begin)
					x, y, _ := yilingPath(line, q)
					f := 1 - .36*math.Sin(math.Pi*q)
					x += f * ((1-q)*(origin[0]-line[0][0]) + q*(goal[0]-line[len(line)-1][0]))
					y += f * ((1-q)*(origin[1]-line[0][1]) + q*(goal[1]-line[len(line)-1][1]))
					if l.Dest == -3 {
						// Lead the column below the tent before it reaches the guy ropes.
						y = max(y, 90-.0017*(x-167)*(x-167))
					}
					guide[k] = cellAt(x, y)
				}
				if j == 0 {
					start = guide[0]
					for !g.clear(start, start, begin) {
						start.x += 3
					}
				}
				path := g.route(start, guide, begin, hold)
				if path == nil {
					if attempt >= 12 || i == 0 {
						t.Fatalf("blocked %d %s leg %d start %v at %d", i, p.Name, j, start, begin)
					}
					first := *p
					copy(s.Troops[1:i+1], s.Troops[:i])
					s.Troops[0] = first
					continue retry
				}
				paths = append(paths, path)
				start = path[len(path)-1]
			}
			for j, path := range paths {
				begin, end := p.Legs[j].steps()
				hold := end
				if j+1 < len(paths) {
					hold, _ = p.Legs[j+1].steps()
				}
				points := make([]yilingPoint, len(path))
				for k, c := range path {
					points[k] = c.point()
				}
				tracks[p.Name] = append(tracks[p.Name], points)
				for k := begin; k < hold; k++ {
					a, b := path[min(k, end)-begin], path[min(k+1, end)-begin]
					layer := k % len(g.layers)
					g.layers[layer] = append(g.layers[layer], footEdge{a, b})
				}
			}
		}
		break
	}
	// Round corners more on open stretches. Each endpoint gets at most
	// half the spare clearance of either adjacent swept segment.
	for _, p := range s.Troops {
		for j, path := range tracks[p.Name] {
			begin, _ := p.Legs[j].steps()
			limit := make([]float64, len(path))
			for i := range limit {
				limit[i] = 5
			}
			for i, b := range path[1:] {
				a := path[i]
				for _, other := range g.layers[(begin+i)%len(g.layers)] {
					o, q := other.a.point(), other.b.point()
					if o == a && q == b {
						continue
					}
					x, y := a[0]-o[0], 1.5*(a[1]-o[1])
					dx, dy := b[0]-q[0]-x, 1.5*(b[1]-q[1])-y
					t := max(0., min(1., -(x*dx+y*dy)/max(1., dx*dx+dy*dy)))
					room := (math.Hypot(x+t*dx, y+t*dy) - 16.05) / 2
					limit[i] = min(limit[i], room)
					limit[i+1] = min(limit[i+1], room)
				}
			}
			base := slices.Clone(path)
			for range 10 {
				prev := path[0]
				for i := 1; i < len(path)-1; i++ {
					a, b := path[i], path[i+1]
					dx := (prev[0]+2*a[0]+b[0])/4 - base[i][0]
					dy := (prev[1]+2*a[1]+b[1])/4 - base[i][1]
					scale := max(1., math.Hypot(dx, 1.5*dy)/limit[i])
					path[i] = yilingPoint{base[i][0] + math.Round(100*dx/scale)/100, base[i][1] + math.Round(100*dy/scale)/100}
					prev = a
				}
			}
		}
	}
	out, err := json.Marshal(tracks)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dir+"tracks.json", out, 0644))
}

// Sample the original route before applying the space-time reservations.
func (s *yilingShot) guidePose(p *yilingTroop, t int) (x, y float64, zone, slot int, face string) {
	now := float64(t) / 60
	zone, slot = p.Home, p.Slot
	origin := s.Paths[p.Legs[0].Path][0]
	offset := p.Legs[0].From
	for _, l := range p.Legs {
		if now < l.Start {
			break
		}
		line := s.Paths[l.Path]
		if now < l.End {
			q := (now - l.Start) / (l.End - l.Start)
			k := 1 - .36*math.Sin(math.Pi*q)
			x, y, face = yilingPath(line, q)
			x += k * ((1-q)*l.From[0] + q*l.To[0])
			y += k * ((1-q)*l.From[1] + q*l.To[1])
			return x, y, 0, 0, face
		}
		origin, offset, zone, slot = line[len(line)-1], l.To, l.Dest, l.Slot
	}
	x, y = origin[0]+offset[0], origin[1]+offset[1]
	return x, y, zone, slot, ""
}

func yilingPath(line []yilingPoint, q float64) (float64, float64, string) {
	length := 0.
	for i, b := range line[1:] {
		a := line[i]
		length += math.Hypot(b[0]-a[0], b[1]-a[1])
	}
	d := q * length
	for i, b := range line[1:] {
		a := line[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		span := math.Hypot(dx, dy)
		if d <= span || i == len(line)-2 {
			face := content.Toward(content.Point{}, content.Point{X: int(dx + 2*dy), Y: int(2*dy - dx)})
			return a[0] + dx*d/span, a[1] + dy*d/span, face
		}
		d -= span
	}
	return line[0][0], line[0][1], ""
}

// Shu holds the escape side of a broken front. Wu stops on the approach
// side, with the extra spears extending the wings.
func contactCell(p *yilingTroop, l yilingLeg, center yilingPoint) yilingPoint {
	if l.Dest < 0 {
		return yilingPoint{center[0] + l.To[0], center[1] + l.To[1]}
	}
	rank := l.Slot
	if l.Dest == 1 {
		if rank >= 6 {
			center[0] += 31
			center[1] -= 26
			rank -= 6
		} else {
			center[0] -= 33
			center[1] += 25
		}
	}
	if strings.HasPrefix(p.Name, "rear-") {
		rank += 9
	}
	offset := [...]footCell{
		{-2, 0}, {1, 1}, {0, -3}, {3, -2}, {-4, 3}, {-1, 4},
		{-2, -5}, {-8, 0}, {-7, 5},
		{-5, -1}, {2, 4}, {1, -6}, {4, -5}, {-6, -4},
	}[rank]
	// Ambushers meet the near flank. Once they join the chase, they
	// arrive behind the column like the other pursuers.
	if p.Home < -1 {
		if l.Dest == 7 {
			offset = [...]footCell{{-4, 6}, {5, 0}, {-1, 7}}[rank-6]
		} else if l.Dest == 6 {
			offset.x, offset.y = offset.y, offset.x
		}
	} else if l.Dest == 2 || l.Dest == 5 || l.Dest == 7 {
		offset.x, offset.y = offset.y, offset.x
	}
	c := cellAt(center[0], center[1])
	return footCell{c.x + offset.x, c.y + offset.y}.point()
}
